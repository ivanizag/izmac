package main

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/ivanizag/izmac"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/pkg/profile"
)

const windowScale = 2

// game drives the ebiten main loop. The emulation runs on its own goroutine,
// this one only reads the frame buffer and pushes the input.
type game struct {
	m         *izmac.Mac
	image     *ebiten.Image
	keyboard  *ebitenKeyboard
	mouse     *ebitenMouse
	clipboard *ebitenClipboard
	menu      *menu
	diagram   *keyboardDiagram
	title     string

	// The size of the screen of the machine, taken from the image it hands
	// over rather than asked for separately. Layout is called on every
	// frame, so it is kept rather than looked up again.
	width  int
	height int

	updates uint64
	paused  bool

	// switchedOffAt is when the machine was seen to be shut down, zero
	// while it is not
	switchedOffAt time.Time
}

/*
switchOffDelay is how long the window stays up once the machine has been shut
down: long enough to see that it was, and to reach for Restart, and short
enough that nobody has to close it by hand.
*/
const switchOffDelay = 2 * time.Second

func (g *game) Update() error {
	if g.switchedOff() {
		return ebiten.Termination
	}

	// The menu takes the keys and the pointer while it is up, so that the
	// machine does not also get them
	if !g.menu.update() {
		g.keyboard.update()
		if !ebiten.IsFocused() {
			g.diagram.releaseAll()
		}
		/*
			The mouse is told of the pointer below the screen as well: it
			has to hear that the pointer left the screen to show it again.
			A click that starts there is the drawing's, which the mouse
			leaves alone since it is not over the screen.
		*/
		g.diagram.update()
		g.mouse.update()
	}

	// A diskette image dropped on the window goes in a drive
	if filename, dropped := pathOfDropped(ebiten.DroppedFiles()); dropped {
		message := insertDropped(g.m, filename)
		g.menu.say(message)
	}

	g.clipboard.update()

	if g.paused != g.m.IsPaused() {
		g.paused = g.m.IsPaused()
		ebiten.SetWindowTitle(g.windowTitle())
	}

	if !g.m.IsPaused() {
		img := g.m.GetImage()
		g.image.WritePixels(img.Pix)
	}

	if g.updates%60 == 0 {
		ebiten.SetWindowTitle(g.windowTitle())
	}
	g.updates++

	return nil
}

/*
switchedOff tells when to close: once the machine has sat on the alert that
says it can be switched off for switchOffDelay. Restart takes it off the alert
and the countdown starts again from nothing.
*/
func (g *game) switchedOff() bool {
	if !g.m.IsReadyToSwitchOff() {
		g.switchedOffAt = time.Time{}
		return false
	}

	if g.switchedOffAt.IsZero() {
		g.switchedOffAt = time.Now()
		return false
	}
	return time.Since(g.switchedOffAt) >= switchOffDelay
}

func (g *game) Draw(dst *ebiten.Image) {
	dst.DrawImage(g.image, nil)
	g.diagram.draw(dst)
	g.menu.draw(dst)
}

func (g *game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return g.width, g.height + g.diagram.visibleHeight()
}

func (g *game) windowTitle() string {
	if g.m.IsPaused() {
		return g.title + " - PAUSED"
	}
	speed := fmt.Sprintf("%0.2f MHz", g.m.GetCurrentFreqMHz())
	if g.m.IsFullSpeed() {
		speed += ", full speed"
	}

	title := fmt.Sprintf("%v - %v", g.title, speed)

	// The mouse only has something to say while there is a pointer to give
	// over or to get back, which a placed one never is
	if hint := g.mouse.hint(); hint != "" {
		title += " - " + hint
	}
	return title
}

func main() {
	config := izmac.NewConfiguration()
	err := config.ParseFlags(os.Args[0], os.Args[1:], os.Stderr)
	if izmac.IsHelpRequested(err) {
		os.Exit(0)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	m, err := izmac.NewMac(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	for _, line := range m.Summary() {
		fmt.Println(line)
	}

	if m.IsProfiling() {
		defer profile.Start().Stop()
	}

	fmt.Print(keyHelp(m))

	err = ebitenRun(m)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// keyHelp is what the frontend says as it starts. The keys that stand in for
// the two the Macintosh keyboard has and a modern one does not are named
// after the host, since they are not called the same thing on all of them.
func keyHelp(m *izmac.Mac) string {
	return `
     F10: Open the menu
      F9: Show or hide the keyboard under the screen
     F11: Force the clipboard of the host into the machine
     F12: Save the screen to a file, as print screen does
      F5: Full speed on and off
 Ctrl-F5: Report the speed reached
      F4: Show or hide the processor trace
 Ctrl-F2: Reset
   Pause: Stop the machine and let it go again

` + mouseHelp(m) + modifierHelp()
}

// mouseHelp says how the mouse of the host reaches the machine, which is one
// of two things and not the same thing to do
func mouseHelp(m *izmac.Mac) string {
	if m.IsAbsoluteMouse() {
		return "The pointer of the machine goes where you point, " +
			"with nothing to click on first.\n"
	}
	return "Click on the window to use the mouse, right click to get the pointer back.\n"
}

// modifierHelp names the keys of the host that the command and option keys of
// the Macintosh are reached with. Two of the host's stand for the command key
// because the host keeps some of its own combinations.
func modifierHelp() string {
	switch runtime.GOOS {
	case "darwin":
		return "The command and option keys are the command key of the Macintosh," +
			" and control is its option key.\n"
	case "windows":
		return "The windows and alt keys are the command key of the Macintosh," +
			" and control is its option key.\n"
	default:
		return "The super and alt keys are the command key of the Macintosh," +
			" and control is its option key.\n"
	}
}

func ebitenRun(m *izmac.Mac) error {
	sound, err := newEbitenAudio(m)
	if err != nil {
		return err
	}

	mouse := newEbitenMouse(m)
	keyboard := newEbitenKeyboard(m)
	clip := newEbitenClipboard(m)
	source, err := loadFont()
	if err != nil {
		return err
	}
	diagram := newKeyboardDiagram(m, keyboard,
		&text.GoTextFace{Source: source, Size: diagramTextSize})
	menu := newMenu(m, mouse, keyboard, clip, diagram, source)

	size := m.GetImage().Bounds().Size()

	g := &game{
		m:         m,
		image:     ebiten.NewImage(size.X, size.Y),
		keyboard:  keyboard,
		mouse:     mouse,
		clipboard: clip,
		menu:      menu,
		diagram:   diagram,
		title:     "izmac - A " + m.Name + " emulator",
		width:     size.X,
		height:    size.Y,
	}

	ebiten.SetWindowSize(size.X*windowScale, size.Y*windowScale)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle(g.title)

	sound.start()

	/*
		Closing the window ends the program as soon as this returns, so the
		machine is told to stop and then waited for. Stopping is when it
		writes back what is left for the diskettes and finishes a page in
		the printer, and a program that has already gone does neither.
	*/
	stopped := make(chan struct{})
	go func() {
		m.Run()
		close(stopped)
	}()
	defer func() {
		m.SendCommand(izmac.CommandKill)
		<-stopped
	}()

	return ebiten.RunGame(g)
}

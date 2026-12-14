package main

import (
	"fmt"
	"strings"

	"github.com/ivanizag/izmac"
)

/*
typeText types on the keyboard of the machine, one key at a time, letting it
run a few frames for every press and release so the keyboard driver sees
them all. A backslash-r or a newline is the Return key, a backslash-e is the
Clear key, which programs that want an escape key take for it, a backslash-w
waits two seconds, and a caret before a letter holds the Command key around
it.

{NN} presses the key of key code NN, in hex, whatever the layout, for the
keys of other keyboards; letters before a colon hold modifiers around it:
{s:06} with Shift, {o:13} with Option, {c:..} with Command.
*/
func typeText(m *izmac.Mac, text string) error {
	codes := izmac.KeyCodes()
	text = strings.ReplaceAll(text, `\r`, "\r")
	text = strings.ReplaceAll(text, `\n`, "\r")
	text = strings.ReplaceAll(text, `\e`, "\x1b")

	press := func(name string, down bool) error {
		code, ok := codes[name]
		if !ok {
			return fmt.Errorf("no key named %v", name)
		}
		// the machine takes the keys as fast as it asks for them: wait
		// for room rather than lose one, up to ten seconds
		for waited := 0; m.KeyboardFull(); waited++ {
			if waited == 600 {
				return fmt.Errorf("the keyboard took no key for ten seconds")
			}
			m.RunFrames(1)
		}
		m.PutKey(code, down)
		m.RunFrames(2)
		return nil
	}

	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\\' && i+1 < len(runes) && runes[i+1] == 'w' {
			// a pause of two seconds, for the program to finish
			i++
			m.RunFrames(120)
			continue
		}
		if r == '{' {
			end := strings.IndexRune(string(runes[i:]), '}')
			if end < 0 {
				return fmt.Errorf("no } after {")
			}
			spec := string(runes[i+1 : i+end])
			i += end
			if err := pressCode(m, codes, spec); err != nil {
				return err
			}
			continue
		}
		command := false
		if r == '^' && i+1 < len(runes) {
			command = true
			i++
			r = runes[i]
		}
		name, shift, ok := keyForRune(r)
		if !ok {
			return fmt.Errorf("can not type %q", r)
		}
		mods := []string{}
		if command {
			mods = append(mods, "Command")
		}
		if shift {
			mods = append(mods, "Shift")
		}
		for _, mod := range mods {
			if err := press(mod, true); err != nil {
				return err
			}
		}
		if err := press(name, true); err != nil {
			return err
		}
		if err := press(name, false); err != nil {
			return err
		}
		for _, mod := range mods {
			if err := press(mod, false); err != nil {
				return err
			}
		}
	}
	return nil
}

// pressCode presses a key by its key code, as {mods:NN} in typeText asks
func pressCode(m *izmac.Mac, codes map[string]uint8, spec string) error {
	mods := ""
	if c := strings.IndexRune(spec, ':'); c >= 0 {
		mods, spec = spec[:c], spec[c+1:]
	}
	var key uint8
	if _, err := fmt.Sscanf(spec, "%x", &key); err != nil || key > 0x3f {
		return fmt.Errorf("bad key code {%v}", spec)
	}
	names := map[rune]string{'s': "Shift", 'o': "Option", 'c': "Command"}
	for _, r := range mods {
		if names[r] == "" {
			return fmt.Errorf("bad modifier %q", r)
		}
	}
	hold := func(down bool) {
		for _, r := range mods {
			m.PutKey(codes[names[r]], down)
			m.RunFrames(2)
		}
	}
	hold(true)
	// the transition code: the key code shifted left, bit 0 set
	m.PutKey(key<<1|1, true)
	m.RunFrames(2)
	m.PutKey(key<<1|1, false)
	m.RunFrames(2)
	hold(false)
	return nil
}

// keyForRune names the key of a character on the United States keyboard,
// and tells if it needs the shift key
func keyForRune(r rune) (string, bool, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return strings.ToUpper(string(r)), false, true
	case r >= 'A' && r <= 'Z':
		return string(r), true, true
	case r >= '0' && r <= '9':
		return string(r), false, true
	}
	plain := map[rune]string{
		' ': "Space", '\r': "Return", '\t': "Tab", '\b': "Backspace",
		'\x1b': "Clear", '`': "Backquote", '-': "Minus", '=': "Equal",
		'[': "LeftBracket",
		']': "RightBracket", '\\': "Backslash", ';': "Semicolon",
		'\'': "Quote", ',': "Comma", '.': "Period", '/': "Slash",
	}
	if name, ok := plain[r]; ok {
		return name, false, true
	}
	shifted := map[rune]string{
		'~': "Backquote", '!': "1", '@': "2", '#': "3", '$': "4", '%': "5",
		'^': "6", '&': "7", '*': "8", '(': "9", ')': "0", '_': "Minus",
		'+': "Equal", '{': "LeftBracket", '}': "RightBracket", '|': "Backslash",
		':': "Semicolon", '"': "Quote", '<': "Comma", '>': "Period", '?': "Slash",
	}
	if name, ok := shifted[r]; ok {
		return name, true, true
	}
	return "", false, false
}

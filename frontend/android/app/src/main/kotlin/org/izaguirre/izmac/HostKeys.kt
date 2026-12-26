package org.izaguirre.izmac

import android.view.KeyEvent

/**
 * The keys of a keyboard plugged in to the telephone, by the name izmac has
 * for the one of the Macintosh each is sent as. It is the pairing of the
 * windowed frontend: alt and meta are the command key, control is option, and
 * escape is clear.
 */
val hostKeys: Map<Int, String> = buildMap {
    for (i in 0..25) put(KeyEvent.KEYCODE_A + i, ('A' + i).toString())
    for (i in 0..9) {
        put(KeyEvent.KEYCODE_0 + i, i.toString())
        put(KeyEvent.KEYCODE_NUMPAD_0 + i, "Keypad$i")
    }

    put(KeyEvent.KEYCODE_MINUS, "Minus")
    put(KeyEvent.KEYCODE_EQUALS, "Equal")
    put(KeyEvent.KEYCODE_LEFT_BRACKET, "LeftBracket")
    put(KeyEvent.KEYCODE_RIGHT_BRACKET, "RightBracket")
    put(KeyEvent.KEYCODE_BACKSLASH, "Backslash")
    put(KeyEvent.KEYCODE_SEMICOLON, "Semicolon")
    put(KeyEvent.KEYCODE_APOSTROPHE, "Quote")
    put(KeyEvent.KEYCODE_GRAVE, "Backquote")
    put(KeyEvent.KEYCODE_COMMA, "Comma")
    put(KeyEvent.KEYCODE_PERIOD, "Period")
    put(KeyEvent.KEYCODE_SLASH, "Slash")

    put(KeyEvent.KEYCODE_SPACE, "Space")
    put(KeyEvent.KEYCODE_TAB, "Tab")
    put(KeyEvent.KEYCODE_ENTER, "Return")
    put(KeyEvent.KEYCODE_DEL, "Backspace")
    put(KeyEvent.KEYCODE_FORWARD_DEL, "Backspace")
    put(KeyEvent.KEYCODE_CAPS_LOCK, "CapsLock")

    put(KeyEvent.KEYCODE_DPAD_LEFT, "Left")
    put(KeyEvent.KEYCODE_DPAD_RIGHT, "Right")
    put(KeyEvent.KEYCODE_DPAD_UP, "Up")
    put(KeyEvent.KEYCODE_DPAD_DOWN, "Down")

    put(KeyEvent.KEYCODE_NUMPAD_ENTER, "Enter")
    put(KeyEvent.KEYCODE_NUMPAD_DOT, "KeypadPeriod")
    put(KeyEvent.KEYCODE_NUMPAD_SUBTRACT, "KeypadMinus")
    put(KeyEvent.KEYCODE_NUMPAD_ADD, "KeypadPlus")
    put(KeyEvent.KEYCODE_NUMPAD_MULTIPLY, "KeypadTimes")
    put(KeyEvent.KEYCODE_NUMPAD_DIVIDE, "KeypadSlash")
    put(KeyEvent.KEYCODE_NUMPAD_EQUALS, "KeypadEquals")
    put(KeyEvent.KEYCODE_NUM_LOCK, "Clear")
    put(KeyEvent.KEYCODE_ESCAPE, "Clear")

    put(KeyEvent.KEYCODE_SHIFT_LEFT, "Shift")
    put(KeyEvent.KEYCODE_SHIFT_RIGHT, "Shift")
    put(KeyEvent.KEYCODE_CTRL_LEFT, "Option")
    put(KeyEvent.KEYCODE_CTRL_RIGHT, "Option")
    put(KeyEvent.KEYCODE_ALT_LEFT, "Command")
    put(KeyEvent.KEYCODE_ALT_RIGHT, "Command")
    put(KeyEvent.KEYCODE_META_LEFT, "Command")
    put(KeyEvent.KEYCODE_META_RIGHT, "Command")
}

package org.izaguirre.izmac

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.RectF
import android.view.HapticFeedbackConstants
import android.view.MotionEvent
import android.view.View
import org.izaguirre.izmac.bridge.Bridge
import org.izaguirre.izmac.bridge.Machine
import kotlin.math.min

/**
 * The keyboard the machine came with, to type on with as many fingers as fit.
 *
 * A key goes down and comes up with the finger, so holding it repeats. Shift,
 * option and command can be held with one finger as another types, or tapped,
 * and then stay down for the next key; caps lock stays down until it is
 * touched again, as the real one does. The keys say what they type with
 * the shift that is down.
 */
class KeyboardView(context: Context) : View(context) {
    private class Key(val name: String, val label: String, val shifted: String, val place: RectF)

    var machine: Machine? = null
        set(value) {
            letGo()
            // Caps lock goes with the machine it was down on
            latched.clear()
            field = value
            keys = if (value == null) emptyList() else keysOf(value)
            arrange()
        }

    private var keys = emptyList<Key>()

    // The part of the keyboard shown, in the units of the keys
    private var columns = Bridge.mainWidth().toFloat()
    private val rows = Bridge.keyRows().toFloat()
    private var unitX = 0f
    private var unitY = 0f
    private var originX = 0f

    /** The key each finger is on, and the modifiers left down by a tap. */
    private val held = mutableMapOf<Int, String>()
    private val latched = mutableSetOf<String>()

    /** The modifiers another key was typed with while they were held. */
    private val used = mutableSetOf<String>()

    private val density = resources.displayMetrics.density
    private val shape = RectF()
    private val fill = Paint(Paint.ANTI_ALIAS_FLAG)
    private val ink = Paint(Paint.ANTI_ALIAS_FLAG).apply { textAlign = Paint.Align.CENTER }

    init {
        setBackgroundColor(CASE)
        isHapticFeedbackEnabled = true
    }

    private fun keysOf(machine: Machine) = (0 until machine.keyCount()).map {
        val key = machine.key(it)
        val x = key.x.toFloat()
        val y = key.y.toFloat()
        Key(key.name, key.label, key.shifted, RectF(x, y, x + key.w.toFloat(), y + key.h.toFloat()))
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) = arrange()

    /** The keypad is only shown where it leaves the keys wide enough to hit. */
    private fun arrange() {
        val main = Bridge.mainWidth().toFloat()
        val all = keys.maxOfOrNull { it.place.right } ?: main
        columns = if (width / all >= SMALLEST_KEY_DP * density) all else main

        unitX = min(width / columns, WIDEST_KEY_DP * density)
        unitY = height / rows
        originX = (width - unitX * columns) / 2
        invalidate()
    }

    private fun isShown(key: Key) = key.place.left < columns

    override fun onDraw(canvas: Canvas) {
        val gap = 1.5f * density
        val down = held.values + latched
        val isShifted = "Shift" in down

        for (key in keys.filter(::isShown)) {
            val isDown = key.name in down
            val label = if (isShifted) key.shifted else key.label
            shape.set(
                originX + key.place.left * unitX + gap, key.place.top * unitY + gap,
                originX + key.place.right * unitX - gap, key.place.bottom * unitY - gap,
            )
            fill.color = if (isDown) KEY_DOWN else KEY
            canvas.drawRoundRect(shape, 3 * density, 3 * density, fill)

            ink.color = if (isDown) KEY else LABEL
            ink.textSize = min(if (label.length > 1) 11 * density else 17 * density, unitY * 0.6f)
            val room = shape.width() - 2 * density
            val wanted = ink.measureText(label)
            if (wanted > room) ink.textSize *= room / wanted
            canvas.drawText(
                label, shape.centerX(),
                shape.centerY() - (ink.ascent() + ink.descent()) / 2, ink,
            )
        }
    }

    private fun keyAt(x: Float, y: Float) = keys.firstOrNull {
        isShown(it) && it.place.contains((x - originX) / unitX, y / unitY)
    }?.name

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        val index = event.actionIndex
        val finger = event.getPointerId(index)
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN, MotionEvent.ACTION_POINTER_DOWN ->
                keyAt(event.getX(index), event.getY(index))?.let { press(finger, it) }

            MotionEvent.ACTION_UP, MotionEvent.ACTION_POINTER_UP -> release(finger)
            MotionEvent.ACTION_CANCEL -> letGo()
        }
        return true
    }

    private fun press(finger: Int, name: String) {
        // The return key and the shifts are in two places
        if (name in held.values) return
        performHapticFeedback(HapticFeedbackConstants.KEYBOARD_TAP)

        if (name in latched) {
            latched -= name
            put(name, false)
            return
        }

        if (name !in MODIFIERS) used += held.values.filter { it in MODIFIERS }
        held[finger] = name
        put(name, true)
    }

    private fun release(finger: Int) {
        val name = held.remove(finger) ?: return

        // A modifier that was only tapped waits for the next key
        if (name in MODIFIERS && !used.remove(name)) {
            latched += name
            invalidate()
            return
        }

        put(name, false)
        if (name !in MODIFIERS) letGoOfLatched()
    }

    /** A key of a keyboard plugged in is typed with the ones tapped here too. */
    fun typedElsewhere(name: String) {
        if (name !in MODIFIERS) letGoOfLatched()
    }

    /** The same key on a keyboard plugged in, which does not stay down by itself. */
    fun toggleCapsLock() {
        val isDown = latched.add(CAPS_LOCK)
        if (!isDown) latched -= CAPS_LOCK
        put(CAPS_LOCK, isDown)
    }

    private fun letGoOfLatched() {
        for (name in latched.filter { it != CAPS_LOCK }) {
            latched -= name
            put(name, false)
        }
    }

    /** Lets go of everything but caps lock, which nobody is holding. */
    fun letGo() {
        for (name in held.values) put(name, false)
        held.clear()
        used.clear()
        letGoOfLatched()
    }

    private fun put(name: String, down: Boolean) {
        machine?.putKey(name, down)
        invalidate()
    }

    private companion object {
        const val CAPS_LOCK = "CapsLock"
        val MODIFIERS = setOf("Shift", "Option", "Command", CAPS_LOCK)

        const val SMALLEST_KEY_DP = 34
        const val WIDEST_KEY_DP = 64

        // The colours of the drawing of the other frontend
        const val CASE = 0xFFC9C3B2.toInt()
        const val KEY = 0xFFEEEADE.toInt()
        const val KEY_DOWN = 0xFF3A3732.toInt()
        const val LABEL = 0xFF201E1B.toInt()
    }
}

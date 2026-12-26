package org.izaguirre.izmac

import android.app.Activity
import android.content.Context
import android.content.res.ColorStateList
import android.content.res.Configuration
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.RippleDrawable
import android.text.TextUtils
import android.view.Gravity
import android.view.View
import android.view.ViewGroup.LayoutParams.MATCH_PARENT
import android.view.ViewGroup.LayoutParams.WRAP_CONTENT
import android.view.WindowInsets
import android.view.WindowInsetsController
import android.widget.FrameLayout
import android.widget.ImageButton
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.Switch
import android.widget.TextView
import kotlin.math.min

/*
The few pieces the pages are made of: a bar on top, and cards of rows under a
heading, which is how the settings of a telephone look. They are made in code,
as the rest of the application is.
*/

fun Context.dp(size: Int) = (size * resources.displayMetrics.density).toInt()

private fun params(width: Int, height: Int, weight: Float = 0f) =
    LinearLayout.LayoutParams(width, height, weight)

/** A column no wider than is comfortable to read, in the middle of what there is. */
class Column(context: Context) : LinearLayout(context) {
    init {
        orientation = VERTICAL
    }

    override fun onMeasure(widthSpec: Int, heightSpec: Int) {
        val width = min(MeasureSpec.getSize(widthSpec), context.dp(640))
        super.onMeasure(MeasureSpec.makeMeasureSpec(width, MeasureSpec.EXACTLY), heightSpec)
    }
}

/** A page with its title in a bar and a column that scrolls under it. */
class Page(activity: Activity, title: String, onBack: (() -> Unit)?) {
    val content = Column(activity)
    val title: TextView
    private val bar = LinearLayout(activity)

    init {
        val isDark = activity.resources.configuration.uiMode and
            Configuration.UI_MODE_NIGHT_MASK == Configuration.UI_MODE_NIGHT_YES
        val margin = activity.dp(16)
        this.title = TextView(activity).apply {
            text = title
            textSize = 22f
            setTextColor(activity.getColor(R.color.text))
            maxLines = 1
            ellipsize = TextUtils.TruncateAt.END
            isAccessibilityHeading = true
        }
        bar.apply {
            gravity = Gravity.CENTER_VERTICAL
            minimumHeight = activity.dp(64)
            setPadding(if (onBack == null) margin else activity.dp(4), 0, activity.dp(12), 0)
            if (onBack != null) {
                addView(activity.iconButton(R.drawable.ic_back, activity.getString(R.string.back), onBack))
            }
            addView(this@Page.title, params(0, WRAP_CONTENT, 1f))
        }
        content.setPadding(margin, 0, margin, activity.dp(32))

        val scroll = ScrollView(activity).apply {
            addView(content, FrameLayout.LayoutParams(MATCH_PARENT, WRAP_CONTENT, Gravity.CENTER_HORIZONTAL))
        }
        val root = LinearLayout(activity).apply {
            orientation = LinearLayout.VERTICAL
            setBackgroundColor(activity.getColor(R.color.background))
            addView(bar, params(MATCH_PARENT, WRAP_CONTENT))
            addView(scroll, params(MATCH_PARENT, 0, 1f))
            setOnApplyWindowInsetsListener { view, insets ->
                val taken = insets.getInsets(
                    WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout()
                )
                view.setPadding(taken.left, taken.top, taken.right, taken.bottom)
                WindowInsets.CONSUMED
            }
        }
        activity.setContentView(root)

        val light = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS or
            WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS
        root.windowInsetsController?.setSystemBarsAppearance(if (isDark) 0 else light, light)
    }

    /** Puts something at the end of the bar. */
    fun addToBar(view: View) = bar.addView(view)
}

fun Context.iconButton(icon: Int, label: String, action: () -> Unit) = ImageButton(this).apply {
    setImageResource(icon)
    imageTintList = ColorStateList.valueOf(context.getColor(R.color.text))
    contentDescription = label
    tooltipText = label
    setBackgroundResource(android.R.drawable.list_selector_background)
    layoutParams = params(dp(48), dp(48))
    setOnClickListener { action() }
}

/** A button with words on it: the main one of a page is filled. */
fun Context.textButton(label: String, isMain: Boolean, action: () -> Unit) = TextView(this).apply {
    text = label
    textSize = 15f
    gravity = Gravity.CENTER
    minHeight = dp(48)
    minWidth = dp(72)
    setPadding(dp(20), dp(8), dp(20), dp(8))
    setTextColor(getColor(if (isMain) R.color.on_accent else R.color.accent))
    background = pressable(if (isMain) R.color.accent else R.color.card, 24)
    // It is a button to whoever has the screen read out
    accessibilityDelegate = object : View.AccessibilityDelegate() {
        override fun onInitializeAccessibilityNodeInfo(
            host: View, info: android.view.accessibility.AccessibilityNodeInfo
        ) {
            super.onInitializeAccessibilityNodeInfo(host, info)
            info.className = android.widget.Button::class.java.name
        }
    }
    setOnClickListener { action() }
}

/** Buttons side by side, as wide as each other. */
fun LinearLayout.buttons(vararg buttons: View) = addView(LinearLayout(context).apply {
    for ((i, button) in buttons.withIndex()) {
        addView(button, params(0, MATCH_PARENT, 1f).apply { if (i > 0) leftMargin = dp(12) })
    }
}, params(MATCH_PARENT, WRAP_CONTENT).apply { topMargin = context.dp(16) })

private fun Context.pressable(color: Int, radius: Int): RippleDrawable {
    val shape = GradientDrawable().apply {
        setColor(getColor(color))
        cornerRadius = dp(radius).toFloat()
    }
    return RippleDrawable(ColorStateList.valueOf(getColor(R.color.pressed)), shape, null)
}

fun LinearLayout.heading(title: Int) = heading(context.getString(title))

fun LinearLayout.heading(title: String) = addView(TextView(context).apply {
    setText(title)
    textSize = 14f
    setTextColor(context.getColor(R.color.accent))
    setPadding(dp(4), dp(24), dp(4), dp(8))
    isAccessibilityHeading = true
})

fun LinearLayout.note(text: String) = addView(TextView(context).apply {
    this.text = text
    textSize = 13f
    setTextColor(context.getColor(R.color.text_secondary))
    setPadding(dp(4), dp(10), dp(4), 0)
})

fun LinearLayout.card(topMargin: Int = 0, fill: LinearLayout.() -> Unit) = addView(
    LinearLayout(context).apply {
        orientation = LinearLayout.VERTICAL
        background = GradientDrawable().apply {
            setColor(context.getColor(R.color.card))
            cornerRadius = dp(16).toFloat()
        }
        clipToOutline = true
        fill()
    },
    params(MATCH_PARENT, WRAP_CONTENT).apply { this.topMargin = context.dp(topMargin) },
)

private fun View.dp(size: Int) = context.dp(size)

/** How much is seen of what can not be done now. */
const val DISABLED = 0.45f

/** A line of a card: what it is, what it is set to, and what is at its end. */
fun Context.rowView(
    title: String,
    detail: String? = null,
    icon: Int? = null,
    isWarning: Boolean = false,
    end: View? = null,
    isEnabled: Boolean = true,
    action: (() -> Unit)? = null,
) = LinearLayout(this).apply {
    gravity = Gravity.CENTER_VERTICAL
    minimumHeight = dp(60)
    setPadding(dp(16), dp(10), dp(if (end is ImageButton) 4 else 16), dp(10))

    if (icon != null) {
        addView(ImageView(context).apply {
            setImageResource(icon)
            imageTintList = ColorStateList.valueOf(getColor(R.color.text_secondary))
        }, params(dp(24), dp(24)).apply { rightMargin = dp(16) })
    }
    addView(LinearLayout(context).apply {
        orientation = LinearLayout.VERTICAL
        addView(TextView(context).apply {
            text = title
            textSize = 16f
            setTextColor(getColor(R.color.text))
        })
        if (!detail.isNullOrEmpty()) addView(TextView(context).apply {
            text = detail
            textSize = 14f
            setTextColor(getColor(if (isWarning) R.color.warning else R.color.text_secondary))
        })
    }, params(0, WRAP_CONTENT, 1f))
    if (end != null) addView(end)

    // What can not be done is there all the same, in grey
    if (!isEnabled) for (i in 0 until childCount) {
        val part = getChildAt(i)
        // A button at the end is for something else than the line
        if (part === end && end is ImageButton) continue
        part.alpha = DISABLED
        part.isEnabled = false
    }
    this.isEnabled = isEnabled
    if (action != null && isEnabled) {
        setBackgroundResource(android.R.drawable.list_selector_background)
        setOnClickListener { action() }
    }
}

fun LinearLayout.row(
    title: String,
    detail: String? = null,
    icon: Int? = null,
    isWarning: Boolean = false,
    end: View? = null,
    isEnabled: Boolean = true,
    action: (() -> Unit)? = null,
) = addView(context.rowView(title, detail, icon, isWarning, end, isEnabled, action))

/** A line that is on or off, wherever it is touched. */
fun LinearLayout.switchRow(
    title: Int, detail: Int, isOn: Boolean, isEnabled: Boolean = true, change: (Boolean) -> Unit,
) {
    val switch = Switch(context).apply {
        isChecked = isOn
        contentDescription = context.getString(title)
        setOnCheckedChangeListener { _, checked -> change(checked) }
    }
    row(context.getString(title), context.getString(detail), end = switch, isEnabled = isEnabled) { switch.toggle() }
}

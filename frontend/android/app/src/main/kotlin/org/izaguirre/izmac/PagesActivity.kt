package org.izaguirre.izmac

import android.content.ContentValues
import android.content.Intent
import android.graphics.BitmapFactory
import android.graphics.Color
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.pdf.PdfDocument
import android.net.Uri
import android.os.Bundle
import android.os.Environment
import android.provider.MediaStore
import android.text.format.DateUtils
import android.view.Gravity
import android.view.ViewGroup.LayoutParams.WRAP_CONTENT
import android.widget.CheckBox
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import java.io.File
import java.time.LocalDateTime
import java.time.format.DateTimeFormatter
import kotlin.concurrent.thread

/**
 * What has been printed, by jobs, to send it as a PDF. The pages are also among
 * the pictures of the user, each by itself; these are copies.
 */
class PagesActivity : DeskActivity() {
    private lateinit var page: Page

    /** The pages that are ticked. */
    private val chosen = mutableSetOf<File>()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        page = Page(this, getString(R.string.printed_pages), ::finish)
        // The last job is likely the one it is opened for
        chosen += Emulator.printedJobs().firstOrNull().orEmpty()
    }

    override fun onMachineChanged() {
        page.content.removeAllViews()
        page.content.show()
    }

    override fun onMessage(text: String) {
        super.onMessage(text)
        // It may be another page that is out
        onMachineChanged()
    }

    private fun LinearLayout.show() {
        val jobs = Emulator.printedJobs()
        chosen.retainAll(jobs.flatten().toSet())
        if (jobs.isEmpty()) return note(getString(R.string.no_pages))

        buttons(
            textButton(getString(R.string.share_pdf), true) { ifChosen(::share) },
            textButton(getString(R.string.delete), false) { ifChosen(::askToDelete) },
        )
        for (job in jobs) {
            heading(DateUtils.formatDateTime(
                context, job.first().lastModified(),
                DateUtils.FORMAT_SHOW_DATE or DateUtils.FORMAT_SHOW_TIME,
            ))
            card { for ((i, file) in job.withIndex()) addView(pageRow(file, i + 1)) }
        }
        note(getString(R.string.about_pages))
    }

    private fun pageRow(file: File, number: Int) = LinearLayout(this).apply {
        gravity = Gravity.CENTER_VERTICAL
        setPadding(dp(16), dp(10), dp(16), dp(10))
        val small = BitmapFactory.Options().apply { inSampleSize = 8 }
        addView(ImageView(context).apply {
            setBackgroundColor(Color.WHITE)
            setImageBitmap(BitmapFactory.decodeFile(file.path, small))
        }, LinearLayout.LayoutParams(dp(64), dp(88)).apply { rightMargin = dp(16) })
        addView(TextView(context).apply {
            text = getString(R.string.page_number, number)
            textSize = 16f
            setTextColor(getColor(R.color.text))
        }, LinearLayout.LayoutParams(0, WRAP_CONTENT, 1f))
        val tick = CheckBox(context).apply {
            contentDescription = getString(R.string.page_number, number)
            isChecked = file in chosen
            setOnCheckedChangeListener { _, isTicked -> if (isTicked) chosen += file else chosen -= file }
        }
        addView(tick)
        setOnClickListener { tick.toggle() }
    }

    /** The ones ticked, in the order they were printed. */
    private fun ifChosen(action: (List<File>) -> Unit) {
        val pages = chosen.sortedBy { it.name }
        if (pages.isEmpty()) onMessage(getString(R.string.no_pages_chosen)) else action(pages)
    }

    private fun askToDelete(pages: List<File>) = confirm(
        resources.getQuantityString(R.plurals.delete_pages, pages.size, pages.size),
        R.string.delete_pages_message, R.string.delete,
    ) {
        pages.forEach { it.delete() }
        onMachineChanged()
    }

    private fun share(pages: List<File>) {
        thread {
            val result = runCatching { savePdf(pages) }
            runOnUiThread {
                if (isDestroyed) return@runOnUiThread
                result.onSuccess(::send).onFailure { onError(it.message ?: it.toString()) }
            }
        }
    }

    private fun send(pdf: Uri) {
        val send = Intent(Intent.ACTION_SEND).setType(PDF).putExtra(Intent.EXTRA_STREAM, pdf)
            .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        // For the sheet to have the right to show what it is
        send.clipData = android.content.ClipData.newRawUri(null, pdf)
        startActivity(Intent.createChooser(send, null))
    }

    /** Writes the PDF in Download/izmac, from where it can be sent. */
    private fun savePdf(pages: List<File>): Uri {
        val now = LocalDateTime.now().format(DateTimeFormatter.ofPattern("yyyyMMdd-HHmmss"))
        val uri = contentResolver.insert(
            MediaStore.Downloads.getContentUri(MediaStore.VOLUME_EXTERNAL_PRIMARY),
            ContentValues().apply {
                put(MediaStore.Downloads.DISPLAY_NAME, "izmac_$now.pdf")
                put(MediaStore.Downloads.MIME_TYPE, PDF)
                put(MediaStore.Downloads.RELATIVE_PATH, Environment.DIRECTORY_DOWNLOADS + "/izmac")
            },
        ) ?: error("there is nowhere to save the PDF")
        val document = PdfDocument()
        try {
            for ((i, file) in pages.withIndex()) {
                val sheet = document.startPage(PdfDocument.PageInfo.Builder(WIDTH, HEIGHT, i + 1).create())
                val picture = BitmapFactory.decodeFile(file.path) ?: error("a page can not be read")
                // The printer leaves a margin at the sides, which its pages do not have
                val width = picture.width * POINTS_PER_DOT
                val left = (WIDTH - width) / 2
                sheet.canvas.drawBitmap(
                    picture, null, RectF(left, 0f, left + width, picture.height * POINTS_PER_DOT), Paint(),
                )
                document.finishPage(sheet)
                picture.recycle()
            }
            contentResolver.openOutputStream(uri)!!.use(document::writeTo)
        } catch (e: Exception) {
            contentResolver.delete(uri, null, null)
            throw e
        } finally {
            document.close()
        }
        return uri
    }

    private companion object {
        const val PDF = "application/pdf"

        // A letter, in points, and the 144 dots an inch the pages are drawn at
        const val WIDTH = 612
        const val HEIGHT = 792
        const val POINTS_PER_DOT = 72f / 144f
    }
}

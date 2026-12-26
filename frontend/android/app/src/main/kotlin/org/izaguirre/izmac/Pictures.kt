package org.izaguirre.izmac

import android.content.ContentValues
import android.content.Context
import android.os.Environment
import android.os.FileObserver
import android.provider.MediaStore
import android.util.Log
import java.io.File
import java.io.OutputStream

/** Puts a picture in Pictures/izmac, where the gallery finds it. */
fun savePicture(context: Context, name: String, write: (OutputStream) -> Unit) {
    val pictures = MediaStore.Images.Media.getContentUri(MediaStore.VOLUME_EXTERNAL_PRIMARY)
    val resolver = context.contentResolver
    val picture = resolver.insert(pictures, ContentValues().apply {
        put(MediaStore.Images.Media.DISPLAY_NAME, name)
        put(MediaStore.Images.Media.MIME_TYPE, "image/png")
        put(MediaStore.Images.Media.RELATIVE_PATH, Environment.DIRECTORY_PICTURES + "/izmac")
        put(MediaStore.Images.Media.IS_PENDING, 1)
    }) ?: error("there is nowhere to save the picture")

    try {
        resolver.openOutputStream(picture)!!.use(write)
    } catch (e: Exception) {
        resolver.delete(picture, null, null)
        throw e
    }
    resolver.update(
        picture, ContentValues().apply { put(MediaStore.Images.Media.IS_PENDING, 0) }, null, null
    )
}

/**
 * Takes the pages the ImageWriter draws out to the pictures of the user as
 * each is finished: the folder izmac leaves them in is one nobody can open.
 */
class PrintedPages(
    private val context: Context,
    private val folder: File,
    /** Where a copy stays, to be sent with the others of its job. */
    private val kept: File,
    private val onPage: () -> Unit,
) : FileObserver(folder, CLOSE_WRITE) {

    override fun startWatching() {
        super.startWatching()
        // The ones finished as the application was ended
        folder.list()?.forEach(::take)
    }

    override fun onEvent(event: Int, path: String?) {
        path?.let(::take)
    }

    @Synchronized
    private fun take(name: String) {
        val page = File(folder, name)
        if (!name.startsWith("izmac_page") || !page.exists()) return
        try {
            savePicture(context, name) { to -> page.inputStream().use { it.copyTo(to) } }
            // The names of izmac start again with each Macintosh: these are in the
            // order the pages came out
            page.copyTo(File(kept, "%d_%s".format(System.currentTimeMillis(), name)), overwrite = true)
            page.delete()
            onPage()
        } catch (e: Exception) {
            Log.e("izmac", "a printed page could not be saved", e)
        }
    }
}

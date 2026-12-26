package org.izaguirre.izmac

import android.database.Cursor
import android.database.MatrixCursor
import android.os.CancellationSignal
import android.os.ParcelFileDescriptor
import android.provider.DocumentsContract
import android.provider.DocumentsContract.Document
import android.provider.DocumentsContract.Root
import android.provider.DocumentsProvider
import android.webkit.MimeTypeMap
import java.io.File
import java.io.FileNotFoundException

/**
 * The folder shared with the Macintoshes, as a place in the Files of the
 * telephone: files are put in it and taken from it there, as they would be in
 * a folder of a computer.
 *
 * A document goes by its path from the folder, which is "/" itself.
 */
class SharedFolderProvider : DocumentsProvider() {
    private val folder
        get() = File(context!!.filesDir, Emulator.SHARED_FOLDER).apply { mkdirs() }.canonicalFile

    override fun onCreate() = true

    private fun fileOf(id: String): File {
        val file = File(folder, id).canonicalFile
        // Whoever asks is another application, and this folder is all it has
        if (file != folder && !file.path.startsWith(folder.path + "/")) throw FileNotFoundException(id)
        if (!file.exists()) throw FileNotFoundException(id)
        return file
    }

    private fun idOf(file: File) = "/" + file.canonicalFile.relativeTo(folder).path

    override fun queryRoots(projection: Array<String>?): Cursor =
        MatrixCursor(projection ?: ROOT_COLUMNS).apply {
            newRow()
                .add(Root.COLUMN_ROOT_ID, "shared")
                .add(Root.COLUMN_DOCUMENT_ID, "/")
                .add(Root.COLUMN_TITLE, context!!.getString(R.string.app_name))
                .add(Root.COLUMN_SUMMARY, context!!.getString(R.string.shared_folder))
                .add(Root.COLUMN_ICON, R.mipmap.ic_launcher)
                .add(Root.COLUMN_FLAGS, Root.FLAG_LOCAL_ONLY or Root.FLAG_SUPPORTS_CREATE or Root.FLAG_SUPPORTS_IS_CHILD)
        }

    override fun queryDocument(id: String, projection: Array<String>?): Cursor =
        MatrixCursor(projection ?: COLUMNS).apply { add(fileOf(id)) }

    override fun queryChildDocuments(id: String, projection: Array<String>?, order: String?): Cursor =
        MatrixCursor(projection ?: COLUMNS).apply {
            // The hidden ones are what a Macintosh keeps with the others
            fileOf(id).listFiles().orEmpty().filter { !it.name.startsWith(".") }.forEach { add(it) }
            setNotificationUri(
                context!!.contentResolver, DocumentsContract.buildChildDocumentsUri(AUTHORITY, id)
            )
        }

    private fun MatrixCursor.add(file: File) {
        val isRoot = file == folder
        val flags = when {
            isRoot -> Document.FLAG_DIR_SUPPORTS_CREATE
            file.isDirectory -> Document.FLAG_DIR_SUPPORTS_CREATE or CHANGES
            else -> Document.FLAG_SUPPORTS_WRITE or CHANGES
        }
        newRow()
            .add(Document.COLUMN_DOCUMENT_ID, idOf(file))
            .add(Document.COLUMN_DISPLAY_NAME, if (isRoot) context!!.getString(R.string.shared_folder) else file.name)
            .add(Document.COLUMN_MIME_TYPE, typeOf(file))
            .add(Document.COLUMN_SIZE, if (file.isDirectory) null else file.length())
            .add(Document.COLUMN_LAST_MODIFIED, file.lastModified())
            .add(Document.COLUMN_FLAGS, flags)
    }

    private fun typeOf(file: File) =
        if (file.isDirectory) Document.MIME_TYPE_DIR
        else MimeTypeMap.getSingleton().getMimeTypeFromExtension(file.extension.lowercase())
            ?: "application/octet-stream"

    override fun getDocumentType(id: String) = typeOf(fileOf(id))

    override fun isChildDocument(parent: String, id: String): Boolean =
        fileOf(id).path.startsWith(fileOf(parent).path + "/")

    override fun openDocument(id: String, mode: String, signal: CancellationSignal?): ParcelFileDescriptor =
        ParcelFileDescriptor.open(fileOf(id), ParcelFileDescriptor.parseMode(mode))

    override fun createDocument(parent: String, type: String, name: String): String {
        val inside = fileOf(parent)
        val wanted = File(File(name).name.ifEmpty { "file" })
        val file = generateSequence(1) { it + 1 }
            .map { i ->
                val extension = wanted.extension.let { if (it.isEmpty()) "" else ".$it" }
                File(inside, if (i == 1) wanted.name else "${wanted.nameWithoutExtension} $i$extension")
            }
            .first { !it.exists() }
        val isMade = if (type == Document.MIME_TYPE_DIR) file.mkdir() else file.createNewFile()
        if (!isMade) throw FileNotFoundException(name)
        changed(inside)
        return idOf(file)
    }

    override fun renameDocument(id: String, name: String): String {
        val file = fileOf(id)
        val renamed = File(file.parentFile, File(name).name)
        if (file == folder || renamed.exists() || !file.renameTo(renamed)) throw FileNotFoundException(name)
        changed(renamed.parentFile!!)
        return idOf(renamed)
    }

    override fun deleteDocument(id: String) {
        val file = fileOf(id)
        if (file == folder || !file.deleteRecursively()) throw FileNotFoundException(id)
        changed(file.parentFile!!)
    }

    private fun changed(inside: File) = context!!.contentResolver.notifyChange(
        DocumentsContract.buildChildDocumentsUri(AUTHORITY, idOf(inside)), null
    )

    private companion object {
        const val AUTHORITY = "org.izaguirre.izmac.shared"
        const val CHANGES = Document.FLAG_SUPPORTS_DELETE or Document.FLAG_SUPPORTS_RENAME

        val ROOT_COLUMNS = arrayOf(
            Root.COLUMN_ROOT_ID, Root.COLUMN_DOCUMENT_ID, Root.COLUMN_TITLE,
            Root.COLUMN_SUMMARY, Root.COLUMN_ICON, Root.COLUMN_FLAGS,
        )
        val COLUMNS = arrayOf(
            Document.COLUMN_DOCUMENT_ID, Document.COLUMN_DISPLAY_NAME, Document.COLUMN_MIME_TYPE,
            Document.COLUMN_SIZE, Document.COLUMN_LAST_MODIFIED, Document.COLUMN_FLAGS,
        )
    }
}

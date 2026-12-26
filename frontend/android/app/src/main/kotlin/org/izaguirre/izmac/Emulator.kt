package org.izaguirre.izmac

import android.app.Application
import android.content.Context
import android.net.Uri
import android.net.wifi.WifiManager
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.provider.OpenableColumns
import android.util.Log
import org.izaguirre.izmac.bridge.Bridge
import org.izaguirre.izmac.bridge.Machine
import org.json.JSONObject
import java.io.File
import java.util.TimeZone
import java.util.concurrent.Executors

/** A disk image of the application's own, that the machine writes to. */
data class Disk(val file: File, val isDiskette: Boolean, val sizeKb: Long) {
    /** What it goes by in the setups. */
    val id: String get() = file.name

    /** The one izmac downloads by itself, which is there to stay. */
    val isBuiltIn get() = file.name in builtIn

    val name: String get() = builtIn[file.name] ?: file.nameWithoutExtension

    val size: String get() = sizeOf(sizeKb)

    fun fits(model: Model) = fits(model, isDiskette, sizeKb)

    /** Whether it is here, and not still to be downloaded. */
    val isHere get() = file.exists()

    companion object {
        val builtIn = mapOf("izmac_macpaint.dsk" to MACPAINT, "izmac_writepaint.dsk" to MACWRITE)
    }
}

fun sizeOf(sizeKb: Long) = when {
    sizeKb < 1024 -> "${sizeKb}K"
    sizeKb % 1024 == 0L || sizeKb > 10 * 1024 -> "${sizeKb / 1024} MB"
    else -> "%.1f MB".format(sizeKb / 1024.0)
}

fun fits(model: Model, isDiskette: Boolean, sizeKb: Long) =
    if (isDiskette) model.takes800K || sizeKb <= 400 else model.hasScsi

/**
 * The machine and its disks, which outlive the activity: Android makes one of
 * those again when it likes, and a Macintosh would not survive it.
 *
 * Everything here is called on the main thread. What takes long is done on
 * one of its own and comes back to it.
 */
object Emulator {
    /** Under the files of the application: the name is the one of the volume. */
    const val SHARED_FOLDER = "Shared"

    interface Listener {
        /** The machine has started, stopped or failed to start. */
        fun onMachineChanged()

        /** Something to tell the user in passing. */
        fun onMessage(text: String)

        /** Something went wrong, and there may be a lot to say about it. */
        fun onError(text: String)
    }

    var machine: Machine? = null
        private set
    var isStarting = false
        private set

    /** The Macintosh that is on, or on its way, or that did not start. */
    var running: Setup? = null
        private set

    /** Why the machine did not start, until it is told to try again. */
    var failure: String? = null
        private set

    /**
     * The screen that is told. Android starts the ones below for a moment, as
     * when the telephone is turned, so the one before is told again after them.
     */
    private var listener: Listener? = null
    private val listeners = mutableListOf<Listener>()

    fun listen(to: Listener) {
        listeners -= to
        listeners += to
        listener = to
    }

    /** With none left, the last one still hears of what goes wrong. */
    fun leave(it: Listener) {
        listeners -= it
        if (listener !== it) return
        val before = listeners.lastOrNull() ?: return
        listener = before
        before.onMachineChanged()
    }

    fun forget(it: Listener) {
        leave(it)
        if (listener === it) listener = null
    }

    private lateinit var app: Application
    private lateinit var folder: File
    private lateinit var library: File
    private lateinit var printed: File
    lateinit var setups: Setups
        private set

    /** What the machine sees over AppleTalk, and other applications in Files. */
    lateinit var sharedFolder: File
        private set
    private lateinit var pages: PrintedPages
    private var sound: Sound? = null
    private var isVisible = false

    private val main = Handler(Looper.getMainLooper())
    private val worker = Executors.newSingleThreadExecutor()
    private val settings
        get() = app.getSharedPreferences("settings", Context.MODE_PRIVATE)!!

    /** Gets ready, once, however many activities there come to be. */
    fun setUp(context: Context) {
        if (::app.isInitialized) return
        app = context.applicationContext as Application
        folder = app.filesDir
        library = File(folder, "disks").apply { mkdirs() }
        sharedFolder = File(folder, SHARED_FOLDER).apply { mkdirs() }
        setups = Setups(settings)
        // What an import that was cut short left
        incoming().deleteRecursively()
        Bridge.setUp(folder.path, TimeZone.getDefault().id)

        printed = File(folder, "pages").apply { mkdirs() }
        pages = PrintedPages(app, folder, printed) {
            main.post { listener?.onMessage(app.getString(R.string.printed_page)) }
        }
        pages.startWatching()
    }

    /** What has been printed, the last first, and the pages of each in order. */
    fun printedJobs(): List<List<File>> {
        val jobs = mutableListOf<MutableList<File>>()
        for (page in printed.listFiles().orEmpty().sortedBy { it.name }) {
            val before = jobs.lastOrNull()?.last()
            if (before != null && page.lastModified() - before.lastModified() < SAME_JOB_MS) {
                jobs.last() += page
            } else {
                jobs += mutableListOf(page)
            }
        }
        return jobs.reversed()
    }

    /** What goes between two pages of a job, at the pace of an ImageWriter. */
    private const val SAME_JOB_MS = 3 * 60_000L

    // The settings

    var isTrackpad: Boolean
        get() = settings.getBoolean("trackpad", false)
        set(value) = settings.edit().putBoolean("trackpad", value).apply()

    var isKeyboardShown: Boolean
        get() = settings.getBoolean("keyboard", true)
        set(value) = settings.edit().putBoolean("keyboard", value).apply()

    // The machine

    /**
     * Turns it on. One that was left on goes on as it was, with the settings it
     * had then: the ones changed since wait for it to restart, as they do when
     * it is on.
     */
    fun start(it: Setup) {
        if (machine != null || isStarting) return
        val setup = leftAs(it) ?: it
        isStarting = true
        running = setup
        failure = null
        listener?.onMachineChanged()

        val files = disks().associateBy { it.id }
        fun paths(ids: List<String>) = ids.mapNotNull { files[it]?.file?.path }.joinToString("\n")
        val bridged = Bridge.newSetup().apply {
            model = setup.model.option
            ramKb = setup.ramKb.toLong()
            diskettes = paths(setup.diskettes)
            hardDisks = paths(setup.attachedHardDisks)
            appleTalk = setup.appleTalk
            sharedFolder = if (setup.sharesFolder) this@Emulator.sharedFolder.path else ""
            // The longest name the Chooser takes
            shareName = Build.MODEL.take(31)
            ethernet = setup.ethernet && setup.model.hasScsi
            printer = setup.printer
            speed = setup.speed
            startDate = setup.startDate
            clipboard = setup.clipboard
            pramFile = setup.pramFile
            stateFile = setup.stateFile
        }
        if (setup.appleTalk == Bridge.AppleTalkUDP) hearTheNetwork()

        worker.execute {
            val result = runCatching { bridged.start() }
            main.post {
                isStarting = false
                machine = result.getOrNull()
                // The disks are known by their names, not by where they are kept
                failure = result.exceptionOrNull()
                    ?.let { it.message ?: it.toString() }?.replace("${library.path}/", "")
                if (machine == null) stopHearing()
                // The application may have left the screen meanwhile
                if (isVisible) resume() else suspend()
                listener?.onMachineChanged()
                machine?.startNote()?.takeIf { it.isNotEmpty() }?.let {
                    listener?.onError(app.getString(R.string.started_afresh, it))
                }
            }
        }
    }

    // The ones left on

    /** It is not the one that is on, but goes on from where it was when it is. */
    fun isAsleep(setup: Setup) = running?.id != setup.id && File(folder, setup.stateFile).exists()

    private fun leftKey(setup: Setup) = "left_${setup.id}"

    /** The diskettes in the drives may be others than the ones of its settings. */
    private fun heldKey(setup: Setup) = "held_${setup.id}"

    /** The settings that one left on has, which may have been changed since. */
    fun leftAs(setup: Setup): Setup? {
        if (!isAsleep(setup)) return null
        val left = settings.getString(leftKey(setup), null) ?: return null
        return runCatching { Setup.fromJson(JSONObject(left)) }.getOrNull()?.copy(name = setup.name)
    }

    /** The disks a Macintosh has, or will have when it is turned on or goes on. */
    private fun disksOf(setup: Setup): Set<String> {
        val on = machine
        val had = running
        return when {
            had != null && had.id == setup.id && on != null ->
                (had.attachedHardDisks + listOf(on.diskette(0), on.diskette(1)).filter { it.isNotEmpty() }.map { File(it).name }).toSet()
            isAsleep(setup) -> settings.getStringSet(heldKey(setup), null) ?: setup.startupDisks
            else -> setup.startupDisks
        }
    }

    /** Whether the one that is on has a disk of this other. */
    fun sharesWithRunning(setup: Setup) =
        running?.let { it.id != setup.id && disksOf(it).any(disksOf(setup)::contains) } == true

    /**
     * The one asleep that has a disk of this one. It could not go on once this
     * one has written there: it is not the disk it knows.
     */
    fun asleepWithDisksOf(setup: Setup): Setup? {
        val disks = disksOf(setup)
        return setups.all.firstOrNull { it.id != setup.id && isAsleep(it) && disksOf(it).any(disks::contains) }
    }

    fun asleepWith(disk: Disk) = setups.all.filter { isAsleep(it) && disk.id in disksOf(it) }

    /**
     * Leaves the one that is on where it is, for another to be on. It says
     * whether it could: if not, it is still on.
     */
    fun putAside(): Boolean {
        val on = machine ?: return false
        if (isStarting) return false
        remember()
        sound?.stop()
        sound = null
        try {
            on.putAside()
        } catch (e: Exception) {
            Log.e("izmac", "it could not be put aside", e)
            listener?.onError(e.message ?: e.toString())
            if (isVisible) resume()
            return false
        }
        machine = null
        running = null
        failure = null
        stopHearing()
        listener?.onMachineChanged()
        return true
    }

    /** What the state does not say of the one that is on. */
    private fun remember() {
        val on = running ?: return
        settings.edit()
            .putStringSet(heldKey(on), disksOf(on))
            .putString(leftKey(on), on.toJson().toString()).apply()
    }

    /** Pulls the plug of one that is asleep. */
    fun forgetState(setup: Setup) {
        File(folder, setup.stateFile).delete()
        settings.edit().remove(heldKey(setup)).remove(leftKey(setup)).apply()
        listener?.onMachineChanged()
    }

    /** Pulls the plug, or takes notice that it did not start. */
    fun stop() {
        if (isStarting) return
        turnOff()
        listener?.onMachineChanged()
    }

    private fun turnOff() {
        sound?.stop()
        sound = null
        val stopping = machine
        machine = null
        running = null
        failure = null
        stopping?.stop()
        stopHearing()
    }

    /** Turns it off and on again, with the setup as it is by now. */
    fun restart() {
        val setup = running?.let { setups[it.id] } ?: return
        if (isStarting) return
        turnOff()
        start(setup)
    }

    // Android leaves out what is sent to everybody on the network unless told

    private var hearing: WifiManager.MulticastLock? = null

    private fun hearTheNetwork() {
        hearing = app.getSystemService(WifiManager::class.java)
            ?.createMulticastLock("izmac")?.apply { acquire() }
    }

    private fun stopHearing() {
        hearing?.release()
        hearing = null
    }

    fun hasRom(model: Model) = Bridge.hasROM(model.option)

    fun forgetRom(model: Model) = Bridge.forgetROM(model.option)

    fun onVisible() {
        isVisible = true
        resume()
    }

    fun onHidden() {
        isVisible = false
        suspend()
    }

    private fun resume() {
        val running = machine ?: return
        running.resume()
        if (sound == null) sound = Sound(running).apply { start() }
    }

    private fun suspend() {
        sound?.stop()
        sound = null
        val on = machine ?: return
        remember()
        try {
            on.suspend()
        } catch (e: Exception) {
            Log.e("izmac", "the diskettes could not be written", e)
            listener?.onError(e.message ?: e.toString())
        }
    }

    // The disks

    /** The disks there are: the ones added and the ones izmac downloads. */
    fun disks(): List<Disk> {
        val added = library.listFiles().orEmpty().toList()
        val downloaded = folder.listFiles { file -> file.name.endsWith(".dsk") }.orEmpty()
        return (added + downloaded)
            .mapNotNull(::read)
            .sortedWith(compareBy(naturalOrder) { it.name })
    }

    /** The diskettes to choose from: a built in one is among them before it is downloaded. */
    fun diskettes(): List<Disk> {
        val here = disks().filter { it.isDiskette }
        val missing = Disk.builtIn.keys.filter { name -> here.none { it.id == name } }
            .map { Disk(File(folder, it), true, 400) }
        return (here + missing).sortedWith(compareBy(naturalOrder) { it.name })
    }

    /** Fetches a built in diskette, and calls back if it could. */
    fun download(disk: Disk, done: () -> Unit) = inTheBackground({ if (it) done() }) {
        Bridge.downloadDisk(disk.file.path)
    }

    private fun read(file: File) = runCatching { Bridge.readDisk(file.path) }.getOrNull()
        ?.let { Disk(file, it.isDiskette, it.sizeKb) }

    /** Whether the machine that is on has it, and so can not lose it. */
    fun isInUse(disk: Disk) = machine?.uses(disk.file.path) == true ||
        isStarting && running?.let { disk.id in it.diskettes || disk.id in it.hardDisks } == true

    fun delete(disk: Disk) {
        disk.file.delete()
        setups.renameDisk(disk.id, null)
    }

    fun rename(disk: Disk, name: String) {
        setups.renameDisk(disk.id, Bridge.renameDisk(disk.file.path, name))
    }

    fun create(name: String, sizeKb: Int, done: (List<Disk>) -> Unit) = addDisks(done) {
        Bridge.createDisk(library.path, name, sizeKb.toLong())
    }

    /** Fetches software of the catalogue, on disks that are the user's from then on. */
    fun download(software: Software, done: (List<Disk>) -> Unit) = addDisks(done) {
        Bridge.downloadSoftware(software.name, library.path)
    }

    /** Copies a disk, which goes on as a disk of its own. */
    fun duplicate(disk: Disk, done: (List<Disk>) -> Unit) = addDisks(done) {
        val extension = disk.file.extension.ifEmpty { "img" }
        val copy = generateSequence(2) { it + 1 }
            .map { File(library, "${disk.name} $it.$extension") }
            .first { !it.exists() }
        withItStill(disk) { disk.file.copyTo(copy) }
        copy.name
    }

    /**
     * Copies files of the user in, unpacking the archives among them. The
     * machine writes on its disks as it runs, which a document of another
     * application does not allow, so they are copies and are exported back.
     */
    fun import(documents: List<Uri>, done: (List<Disk>) -> Unit) = addDisks(done) {
        documents.joinToString("\n") { document ->
            val copy = File(incoming().apply { mkdirs() }, nameOf(document))
            try {
                app.contentResolver.openInputStream(document)!!.use { from ->
                    copy.outputStream().use { from.copyTo(it) }
                }
                Bridge.importDisks(copy.path, library.path)
            } finally {
                copy.delete()
            }
        }
    }

    /** Runs what makes disks, whose names it returns one to a line. */
    private fun addDisks(done: (List<Disk>) -> Unit, work: () -> String) {
        var added = emptyList<Disk>()
        inTheBackground({ done(added) }) {
            added = work().lines().filter { it.isNotEmpty() }.mapNotNull { read(File(library, it)) }
        }
    }

    /** Copies a disk out, and calls back if it could. */
    fun export(disk: Disk, document: Uri, done: () -> Unit) = inTheBackground({ if (it) done() }) {
        withItStill(disk) {
            // Whatever was in the document is replaced, not written over
            app.contentResolver.openOutputStream(document, "wt")!!.use { to ->
                disk.file.inputStream().use { it.copyTo(to) }
            }
        }
    }

    /**
     * Reads a disk with the machine stopped and everything written back, if it
     * has it, so that what is read is all of a piece.
     */
    private fun withItStill(disk: Disk, read: () -> Unit) {
        val held = machine?.takeIf { it.uses(disk.file.path) }
        held?.suspend()
        try {
            read()
        } finally {
            main.post { if (isVisible && held != null && held === machine) held.resume() }
        }
    }

    fun importRom(model: Model, document: Uri, done: () -> Unit) {
        inTheBackground({ done() }) {
            val copy = File(incoming().apply { mkdirs() }, "rom")
            try {
                app.contentResolver.openInputStream(document)!!.use { from ->
                    copy.outputStream().use { from.copyTo(it) }
                }
                Bridge.importROM(copy.path, model.option)
            } finally {
                copy.delete()
            }
        }
    }

    private fun incoming() = File(app.cacheDir, "incoming")

    private fun nameOf(document: Uri): String {
        val name = app.contentResolver
            .query(document, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)
            ?.use { if (it.moveToFirst()) it.getString(0) else null }
        // Another application gives the name, which is not to lead elsewhere
        return File(name ?: "disk").name.ifEmpty { "disk" }.let { if (it == "..") "disk" else it }
    }

    /** Does something with files, says what went wrong, and calls back. */
    private fun inTheBackground(done: (isDone: Boolean) -> Unit, work: () -> Unit) {
        worker.execute {
            val result = runCatching(work)
            main.post {
                result.exceptionOrNull()?.let {
                    Log.w("izmac", it)
                    listener?.onError(it.message ?: it.toString())
                }
                done(result.isSuccess)
            }
        }
    }
}

/** As people order names: the 10 goes after the 9. */
private val naturalOrder = Comparator<String> { a, b ->
    fun parts(name: String) = Regex("\\d+|\\D+").findAll(name.lowercase()).map { it.value }.toList()
    val left = parts(a)
    val right = parts(b)
    for ((x, y) in left.zip(right)) {
        val m = x.toBigIntegerOrNull()
        val n = y.toBigIntegerOrNull()
        val order = if (m != null && n != null) m.compareTo(n) else x.compareTo(y)
        if (order != 0) return@Comparator order
    }
    left.size - right.size
}

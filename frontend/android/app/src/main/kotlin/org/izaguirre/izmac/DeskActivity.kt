package org.izaguirre.izmac

import android.app.Activity
import android.app.AlertDialog
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.text.InputType
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.ArrayAdapter
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.RadioButton
import android.widget.RadioGroup
import android.widget.ScrollView
import android.widget.Toast

/**
 * What the screens of the application share: the disks are chosen, added and
 * made from all of them, and the files of the telephone are asked for in the
 * same way.
 */
abstract class DeskActivity : Activity(), Emulator.Listener {
    /** The disk being exported while the user says where to. */
    private var exporting: String? = null

    /** The model whose ROM is being looked for. */
    private var romModel: String? = null

    /**
     * What to do with the disks being picked. It is lost if Android ends the
     * application meanwhile: they are added all the same, to be found there.
     */
    private var onAdded: (List<Disk>) -> Unit = {}

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        exporting = savedInstanceState?.getString("exporting")
        romModel = savedInstanceState?.getString("romModel")
        Emulator.setUp(this)
    }

    override fun onStart() {
        super.onStart()
        Emulator.listen(this)
        onMachineChanged()
    }

    override fun onStop() {
        Emulator.leave(this)
        super.onStop()
    }

    override fun onDestroy() {
        Emulator.forget(this)
        super.onDestroy()
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        outState.putString("exporting", exporting)
        outState.putString("romModel", romModel)
    }

    override fun onMessage(text: String) = Toast.makeText(this, text, Toast.LENGTH_LONG).show()

    /** In a dialog, for a message of the system is cut at two lines and goes away. */
    override fun onError(text: String) {
        if (isFinishing || isDestroyed) return
        AlertDialog.Builder(this)
            .setMessage(text.replaceFirstChar { it.uppercase() })
            .setPositiveButton(android.R.string.ok, null)
            .show()
    }

    // Questions

    fun confirm(title: String, message: Int, yes: Int, no: Int = R.string.cancel, action: () -> Unit) {
        AlertDialog.Builder(this)
            .setTitle(title)
            .setMessage(message)
            .setPositiveButton(yes) { _, _ -> action() }
            .setNegativeButton(no, null)
            .show()
    }

    /**
     * Goes to a Macintosh. The one that is on, if it is another, is left where
     * it is, unless they share a disk: only one of them can have it.
     */
    fun open(setup: Setup, gone: () -> Unit = {}) {
        val other = if (Emulator.running?.id == setup.id) null else Emulator.asleepWithDisksOf(setup)
        if (other != null) {
            AlertDialog.Builder(this)
                .setTitle(getString(R.string.shares_disk, setup.name, other.name))
                .setMessage(getString(R.string.shares_asleep, other.name))
                .setPositiveButton(R.string.go_to_other) { _, _ -> open(other, gone) }
                .setNeutralButton(R.string.turn_it_off) { _, _ ->
                    Emulator.forgetState(other)
                    open(setup, gone)
                }
                .setNegativeButton(R.string.cancel, null)
                .show()
            return
        }
        val go = {
            startActivity(MachineActivity.intent(this, setup))
            gone()
        }
        val on = Emulator.running
        when {
            on == null || on.id == setup.id -> go()
            Emulator.isStarting -> onMessage(getString(R.string.still_starting, on.name))
            Emulator.machine == null -> {
                Emulator.stop()
                go()
            }
            Emulator.sharesWithRunning(setup) -> AlertDialog.Builder(this)
                .setTitle(getString(R.string.shares_disk, setup.name, on.name))
                .setMessage(getString(R.string.shares_disk_on, on.name))
                .setPositiveButton(R.string.turn_it_off) { _, _ ->
                    Emulator.stop()
                    go()
                }
                .setNegativeButton(R.string.cancel, null)
                .show()
            else -> if (Emulator.putAside()) go()
        }
    }

    /** One of a few, the one there is marked. */
    fun <T> choose(title: Int, options: List<Pair<T, String>>, current: T, chosen: (T) -> Unit) {
        AlertDialog.Builder(this)
            .setTitle(title)
            .setSingleChoiceItems(
                options.map { it.second }.toTypedArray(), options.indexOfFirst { it.first == current }
            ) { dialog, i ->
                dialog.dismiss()
                chosen(options[i].first)
            }
            .setNegativeButton(R.string.cancel, null)
            .show()
    }

    /** A line of a menu. One with a reason not to is in grey, and says it. */
    class Action(val label: Int, val whyNot: Int? = null, val run: () -> Unit)

    fun menu(title: String, actions: List<Action>) {
        AlertDialog.Builder(this)
            .setTitle(title)
            .setAdapter(object : ArrayAdapter<Action>(this, 0, actions) {
                override fun areAllItemsEnabled() = false
                override fun isEnabled(position: Int) = actions[position].whyNot == null

                override fun getView(position: Int, old: View?, parent: ViewGroup): View {
                    val action = actions[position]
                    return rowView(
                        getString(action.label), action.whyNot?.let(::getString), isEnabled = action.whyNot == null,
                    )
                }
            }) { _, i -> actions[i].run() }
            .setNegativeButton(R.string.cancel, null)
            .show()
    }

    /** Opens a page of the web in whatever the telephone has for it. */
    fun browse(url: String) {
        runCatching { startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url))) }.onFailure { onError(url) }
    }

    fun askForName(title: Int, current: String, named: (String) -> Unit) {
        val field = nameField(current)
        AlertDialog.Builder(this)
            .setTitle(title)
            .setView(inDialog(field))
            .setPositiveButton(R.string.ok) { _, _ ->
                field.text.toString().trim().takeIf { it.isNotEmpty() }?.let(named)
            }
            .setNegativeButton(R.string.cancel, null)
            .create().withKeyboard(field)
    }

    private fun nameField(current: String) = EditText(this).apply {
        inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_CAP_SENTENCES
        setSingleLine()
        setText(current)
        selectAll()
    }

    private fun inDialog(vararg views: View) = LinearLayout(this).apply {
        orientation = LinearLayout.VERTICAL
        setPadding(dp(20), dp(8), dp(20), 0)
        views.forEach(::addView)
    }

    private fun AlertDialog.withKeyboard(field: View) {
        window?.setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_STATE_VISIBLE)
        show()
        field.requestFocus()
    }

    // The disks

    fun iconOf(disk: Disk) = if (disk.isDiskette) R.drawable.ic_disks else R.drawable.ic_hard_disk

    /**
     * Chooses a disk of those that fit somewhere, or adds or makes another one
     * for it. The ones that are somewhere already are shown, with where that
     * is, but can not be chosen: a list without them looks like they are lost.
     */
    fun chooseDisk(
        title: Int, diskettes: Boolean, model: Model, placeOf: (Disk) -> Int?, chosen: (Disk) -> Unit,
    ) {
        val all = if (diskettes) Emulator.diskettes() else Emulator.disks().filter { !it.isDiskette }
        val whyNot = { disk: Disk -> placeOf(disk) ?: if (disk.fits(model)) null else R.string.not_for_model }
        val disks = all.sortedBy { whyNot(it) != null }
        fun added(added: List<Disk>) {
            val right = added.filter { it.isDiskette == diskettes && it.fits(model) }
            when {
                right.size == 1 -> chosen(right[0])
                right.isEmpty() && added.isNotEmpty() -> onMessage(getString(R.string.added_others))
                added.isNotEmpty() -> chooseDisk(title, diskettes, model, placeOf, chosen)
            }
        }

        val dialog = AlertDialog.Builder(this)
            .setTitle(title)
            .setPositiveButton(R.string.from_files) { _, _ -> addDisks(::added) }
            .setNeutralButton(R.string.new_disk) { _, _ -> newDisk(diskettes, ::added) }
            .setNegativeButton(R.string.cancel, null)
        // The last line is no disk, but the way to the ones to download
        val lines = disks + null
        dialog.setAdapter(object : ArrayAdapter<Disk?>(this, 0, lines) {
            override fun areAllItemsEnabled() = false
            override fun isEnabled(position: Int) = lines[position]?.let(whyNot) == null

            override fun getView(position: Int, old: View?, parent: ViewGroup): View {
                val disk = lines[position]
                    ?: return rowView(getString(R.string.download_software), icon = R.drawable.ic_add)
                val reason = whyNot(disk)
                return rowView(disk.name, describe(disk, reason), iconOf(disk), isEnabled = reason == null)
            }
        }) { _, i ->
            lines[i]?.let { fetch(it, chosen) }
                ?: chooseSoftware(diskettes, model, ::added)
        }
        dialog.show()
    }

    private fun describe(disk: Disk, reason: Int?): String {
        val more = reason ?: if (disk.isHere) null else R.string.to_download
        return if (more == null) disk.size else disk.size + " · " + getString(more)
    }

    /** The software there is to download, and what comes of the one chosen. */
    fun chooseSoftware(diskettes: Boolean?, model: Model?, added: (List<Disk>) -> Unit) {
        val here = Emulator.disks().map { it.name }.toSet()
        val list = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL }
        val dialog = AlertDialog.Builder(this)
            .setTitle(R.string.software)
            .setView(ScrollView(this).apply { addView(list) })
            .setNegativeButton(R.string.cancel, null)
            .create()
        for ((group, some) in Software.all.filter { diskettes == null || it.isDiskette == diskettes }.groupBy { it.group }) {
            list.heading(group)
            // A heading is made for a page, which has margins of its own
            list.getChildAt(list.childCount - 1).setPadding(dp(16), dp(16), dp(16), dp(4))
            for (software in some) {
                val whyNot = when {
                    here.containsAll(software.disks) -> R.string.here_already
                    software.needsUnar -> R.string.needs_computer
                    model != null && !software.fits(model) -> R.string.not_for_model
                    else -> null
                }
                val get = {
                    dialog.dismiss()
                    onMessage(getString(R.string.downloading, software.name))
                    Emulator.download(software) { disks ->
                        if (!isDestroyed && disks.isNotEmpty()) {
                            onMessage(getString(R.string.downloaded, software.name))
                            added(disks)
                        }
                    }
                }
                val state = if (whyNot == null) "" else " · " + getString(whyNot)
                list.row(
                    software.name, software.about + "\n" + software.size + state,
                    if (software.isDiskette) R.drawable.ic_disks else R.drawable.ic_hard_disk,
                    end = iconButton(R.drawable.ic_info, getString(R.string.info_of, software.name)) {
                        showInfo(software, whyNot, get)
                    },
                    isEnabled = whyNot == null,
                    action = get,
                )
            }
        }
        dialog.show()
    }

    /** What something to download is and where it comes from, with its links. */
    fun showInfo(software: Software, whyNot: Int?, get: (() -> Unit)?) {
        val list = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL }
        with(list) {
            row(getString(R.string.about_it), getString(R.string.about_it_page), R.drawable.ic_link) {
                browse("$ACTIVITIES/${software.activity}.md")
            }
            row(getString(R.string.comes_from), software.source, R.drawable.ic_link) { browse(software.sourceUrl) }
            val kind = if (software.isDiskette) R.plurals.diskettes_of else R.plurals.hard_disks_of
            row(
                getString(R.string.what_it_is),
                resources.getQuantityString(kind, software.disks.size, software.disks.size, sizeOf(software.sizeKb)),
                if (software.isDiskette) R.drawable.ic_disks else R.drawable.ic_hard_disk,
            )
            row(
                getString(R.string.the_download),
                getString(R.string.download_detail, sizeOf(software.downloadKb), software.format),
                R.drawable.ic_download,
            )
            if (whyNot != null && get != null) note(getString(R.string.can_not_download, getString(whyNot)))
        }
        if (whyNot != null && get != null) list.getChildAt(list.childCount - 1).setPadding(dp(16), dp(8), dp(16), 0)

        val dialog = AlertDialog.Builder(this)
            .setTitle(software.name)
            .setMessage(software.about)
            .setView(ScrollView(this).apply { addView(list) })
            .setNegativeButton(R.string.close, null)
        if (get != null) dialog.setPositiveButton(R.string.download) { _, _ -> get() }
        dialog.show().getButton(AlertDialog.BUTTON_POSITIVE)?.isEnabled = whyNot == null
    }

    /** Sees that a disk is here before it is used. */
    protected fun fetch(disk: Disk, chosen: (Disk) -> Unit) {
        if (disk.isHere) return chosen(disk)
        onMessage(getString(R.string.downloading, disk.name))
        Emulator.download(disk) { if (!isDestroyed) chosen(disk) }
    }

    /** Makes an empty disk, of either kind if it is not said which. */
    fun newDisk(diskettes: Boolean?, added: (List<Disk>) -> Unit) {
        val sizes = listOf(
            800 to R.string.size_800, 400 to R.string.size_400,
            5 * 1024 to R.string.size_5m, 20 * 1024 to R.string.size_20m,
            40 * 1024 to R.string.size_40m, 80 * 1024 to R.string.size_80m,
        ).filter { diskettes == null || (it.first <= 800) == diskettes }

        val field = nameField(getString(R.string.untitled))
        val group = RadioGroup(this).apply { setPadding(0, dp(12), 0, 0) }
        for ((sizeKb, label) in sizes) group.addView(RadioButton(this).apply {
            id = sizeKb
            setText(label)
            minHeight = dp(44)
        })
        group.check(if (diskettes == false) 20 * 1024 else 800)

        AlertDialog.Builder(this)
            .setTitle(R.string.new_disk_title)
            .setView(inDialog(field, group))
            .setPositiveButton(R.string.create) { _, _ ->
                Emulator.create(field.text.toString(), group.checkedRadioButtonId, ifStillHere(added))
            }
            .setNegativeButton(R.string.cancel, null)
            .show()
    }

    /** What comes back from another thread may find the screen gone. */
    private fun ifStillHere(action: (List<Disk>) -> Unit): (List<Disk>) -> Unit =
        { if (!isDestroyed) action(it) }

    // The files of the user

    private fun pick(request: Int, several: Boolean) = startActivityForResult(
        Intent(Intent.ACTION_OPEN_DOCUMENT)
            .addCategory(Intent.CATEGORY_OPENABLE)
            .setType("*/*")
            .putExtra(Intent.EXTRA_ALLOW_MULTIPLE, several),
        request,
    )

    fun addDisks(added: (List<Disk>) -> Unit) {
        onAdded = added
        pick(PICK_DISKS, true)
    }

    fun pickRom(model: Model) {
        romModel = model.option
        pick(PICK_ROM, false)
    }

    fun pickExport(disk: Disk) {
        exporting = disk.file.path
        startActivityForResult(
            Intent(Intent.ACTION_CREATE_DOCUMENT)
                .addCategory(Intent.CATEGORY_OPENABLE)
                .setType("application/octet-stream")
                .putExtra(Intent.EXTRA_TITLE, disk.name + "." + disk.file.extension),
            PICK_EXPORT,
        )
    }

    @Deprecated("The one there is without a library of Google's")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        if (resultCode != RESULT_OK || data == null) return
        when (requestCode) {
            PICK_DISKS -> {
                val several = data.clipData
                val documents = if (several != null) {
                    (0 until several.itemCount).map { several.getItemAt(it).uri }
                } else {
                    listOfNotNull(data.data)
                }
                onMessage(getString(R.string.adding))
                Emulator.import(documents, ifStillHere {
                    onAdded(it)
                    onMachineChanged()
                })
            }

            PICK_ROM -> data.data?.let { document ->
                Emulator.importRom(Model.of(romModel.orEmpty()), document) {
                    if (!isDestroyed) onMachineChanged()
                }
            }

            PICK_EXPORT -> {
                val disk = Emulator.disks().firstOrNull { it.file.path == exporting }
                val document = data.data
                if (disk != null && document != null) {
                    Emulator.export(disk, document) { onMessage(getString(R.string.exported)) }
                }
            }
        }
    }

    private companion object {
        const val PICK_DISKS = 1
        const val PICK_ROM = 2
        const val PICK_EXPORT = 3
    }
}

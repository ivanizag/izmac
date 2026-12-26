package org.izaguirre.izmac

import android.app.AlertDialog
import android.content.Intent
import android.os.Bundle
import android.widget.LinearLayout

const val REPOSITORY = "https://github.com/ivanizag/izmac"
const val ACTIVITIES = "$REPOSITORY/blob/main/doc/activities"

/**
 * The first screen: the Macintoshes there are, to start and to set up, and the
 * disks to put in them.
 */
class HomeActivity : DeskActivity() {
    private lateinit var page: Page
    private var showsDisks = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        showsDisks = savedInstanceState?.getBoolean("disks") ?: false
        page = Page(this, getString(R.string.app_name), null)
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        outState.putBoolean("disks", showsDisks)
    }

    override fun onMachineChanged() {
        page.content.removeAllViews()
        page.content.show()
    }

    private fun LinearLayout.show() {
        fun tab(label: Int, disks: Boolean) = textButton(getString(label), showsDisks == disks) {
            showsDisks = disks
            onMachineChanged()
        }.apply { isSelected = showsDisks == disks }
        buttons(tab(R.string.macintoshes, false), tab(R.string.disks, true))
        if (showsDisks) showDisks() else showSetups()
    }

    // The Macintoshes

    private fun LinearLayout.showSetups() {
        val disks = Emulator.disks().associateBy { it.id }
        for (setup in Emulator.setups.all) card(topMargin = 16) {
            val isOn = Emulator.running?.id == setup.id
            val settings = iconButton(R.drawable.ic_settings, getString(R.string.settings_of, setup.name)) {
                startActivity(SetupActivity.intent(this@HomeActivity, setup))
            }
            row(setup.name, describe(setup, disks), R.drawable.ic_mac, end = settings) { open(setup) }
            if (isOn) row(
                getString(
                    when {
                        Emulator.failure != null -> R.string.did_not_start
                        Emulator.isStarting -> R.string.starting
                        else -> R.string.is_on
                    }
                ),
                Emulator.failure,
                isWarning = Emulator.failure != null,
                end = if (Emulator.machine == null) null else textButton(getString(R.string.turn_off), false) {
                    askToTurnOff { Emulator.stop() }
                },
            ) { open(setup) }
            else if (Emulator.isAsleep(setup)) row(
                getString(R.string.is_asleep),
                end = textButton(getString(R.string.turn_off), false) {
                    confirm(
                        getString(R.string.turn_off_question, setup.name), R.string.turn_off_asleep, R.string.turn_off,
                    ) { Emulator.forgetState(setup) }
                },
            ) { open(setup) }
        }
        buttons(textButton(getString(R.string.new_macintosh), false) { newSetup() })
        if (Emulator.setups.all.any { !Emulator.hasRom(it.model) }) note(getString(R.string.first_time))
        showAbout()
    }

    /** What this is, and where there is more. */
    private fun LinearLayout.showAbout() {
        val pages = Emulator.printedJobs().sumOf { it.size }
        card(topMargin = 16) {
            row(
                getString(R.string.printed_pages),
                if (pages == 0) getString(R.string.no_pages) else resources.getQuantityString(R.plurals.pages, pages, pages),
                R.drawable.ic_printer, isEnabled = pages > 0,
            ) { startActivity(Intent(this@HomeActivity, PagesActivity::class.java)) }
        }
        heading(R.string.about)
        card {
            row(getString(R.string.activities), getString(R.string.activities_about), R.drawable.ic_mac) {
                browse("$ACTIVITIES/README.md")
            }
            row(getString(R.string.repository), getString(R.string.repository_about), R.drawable.ic_link) {
                browse(REPOSITORY)
            }
        }
        val version = packageManager.getPackageInfo(packageName, 0).versionName
        note(getString(R.string.about_izmac, version))
    }

    private fun describe(setup: Setup, disks: Map<String, Disk>): String {
        val machine = listOfNotNull(
            setup.model.label.takeIf { it != setup.name },
            memoryOf(setup.ramKb),
            speeds.firstOrNull { it.first == setup.speed && it.first != "plus" }?.let { getString(it.second) },
        ).joinToString(" · ")
        val names = (setup.diskettes + setup.attachedHardDisks).mapNotNull { disks[it]?.name }
        return machine + "\n" + names.joinToString(", ").ifEmpty { setup.model.firstDiskette }
    }

    private fun askToTurnOff(action: () -> Unit) = confirm(
        getString(R.string.turn_off_question, Emulator.running?.name.orEmpty()),
        R.string.turn_off_message, R.string.turn_off, action = action,
    )

    private fun newSetup(disk: Disk? = null) = chooseModel(this, null, { if (disk?.fits(it) == false) R.string.not_for_model else null }) { model ->
        val setup = Setup.new(Emulator.setups.freeName(model.label), model).run {
            when {
                disk == null -> this
                disk.isDiskette -> copy(diskettes = listOf(disk.id))
                else -> copy(hardDisks = listOf(disk.id))
            }
        }
        Emulator.setups.put(setup)
        // It is among the others when its settings are left
        showsDisks = false
        startActivity(SetupActivity.intent(this, setup))
    }

    // The disks

    private fun LinearLayout.showDisks() {
        buttons(
            textButton(getString(R.string.from_files), false) { addDisks {} },
            textButton(getString(R.string.new_disk), false) { newDisk(null) { onMachineChanged() } },
        )
        buttons(textButton(getString(R.string.download_software), false) {
            chooseSoftware(null, null) { onMachineChanged() }
        })
        val disks = Emulator.diskettes() + Emulator.disks().filter { !it.isDiskette }
        for ((title, some) in listOf(
            R.string.diskettes to disks.filter { it.isDiskette },
            R.string.hard_disks to disks.filter { !it.isDiskette },
        )) {
            if (some.isEmpty()) continue
            heading(title)
            card {
                for (disk in some) {
                    val more = iconButton(R.drawable.ic_more, getString(R.string.actions_of, disk.name)) { showDisk(disk) }
                    more.isEnabled = disk.isHere
                    more.alpha = if (disk.isHere) 1f else DISABLED
                    row(disk.name, describe(disk), iconOf(disk), end = more) {
                        if (disk.isHere) showDisk(disk) else fetch(disk) { onMachineChanged() }
                    }
                }
            }
        }
        note(getString(R.string.about_disks))
    }

    private fun describe(disk: Disk): String {
        val users = Emulator.setups.using(disk.id).joinToString(", ") { it.name }
        return disk.size + when {
            !disk.isHere -> " · " + getString(R.string.to_download)
            Emulator.isInUse(disk) -> " · " + getString(R.string.in_use_now)
            Emulator.asleepWith(disk).isNotEmpty() ->
                " · " + getString(R.string.in_use_asleep, Emulator.asleepWith(disk).joinToString(", ") { it.name })
            users.isNotEmpty() -> " · " + getString(R.string.used_by, users)
            else -> ""
        }
    }

    private fun showDisk(disk: Disk) {
        // The machine writes on its disks by the names it was given
        val busy = when {
            Emulator.isInUse(disk) -> R.string.in_use_explained
            Emulator.asleepWith(disk).isNotEmpty() -> R.string.asleep_explained
            else -> null
        }
        val activity = Software.activityOf(disk)
        val actions = listOf(
            Action(R.string.new_macintosh_with) { newSetup(disk) },
            Action(R.string.about_it, if (activity == null) R.string.no_activity else null) {
                browse("$ACTIVITIES/$activity.md")
            },
            Action(R.string.info, if (Software.of(disk) == null) R.string.no_info else null) {
                Software.of(disk)?.let { showInfo(it, null, null) }
            },
            Action(R.string.rename, busy) { rename(disk) },
            Action(R.string.duplicate) { Emulator.duplicate(disk) { if (!isDestroyed) onMachineChanged() } },
            Action(R.string.export) { pickExport(disk) },
            Action(R.string.delete, busy) { askToDelete(disk) },
        )
        menu(disk.name, actions)
    }

    private fun rename(disk: Disk) = askForName(R.string.rename, disk.name) { name ->
        runCatching { Emulator.rename(disk, name) }.onFailure { onError(it.message.orEmpty()) }
        onMachineChanged()
    }

    private fun askToDelete(disk: Disk) = confirm(
        getString(R.string.delete_question, disk.name), R.string.delete_disk_message, R.string.delete,
    ) {
        Emulator.delete(disk)
        onMachineChanged()
    }
}

fun memoryOf(ramKb: Int) = if (ramKb < 1024) "${ramKb}K" else "${ramKb / 1024} MB"

/** The models, with what makes each different. */
fun chooseModel(
    activity: DeskActivity, current: Model?, whyNot: (Model) -> Int? = { null }, chosen: (Model) -> Unit,
) {
    val list = LinearLayout(activity).apply { orientation = LinearLayout.VERTICAL }
    val dialog = AlertDialog.Builder(activity)
        .setTitle(R.string.model)
        .setView(android.widget.ScrollView(activity).apply { addView(list) })
        .setNegativeButton(R.string.cancel, null)
        .create()
    for (model in Model.entries) list.row(
        model.label, activity.getString(whyNot(model) ?: model.about),
        if (model == current) R.drawable.ic_check else R.drawable.ic_mac,
        isEnabled = whyNot(model) == null,
    ) {
        dialog.dismiss()
        chosen(model)
    }
    dialog.show()
}

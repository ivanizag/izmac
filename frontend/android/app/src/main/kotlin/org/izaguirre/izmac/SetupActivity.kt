package org.izaguirre.izmac

import android.app.DatePickerDialog
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.widget.LinearLayout
import java.io.File
import java.time.LocalDate
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

/**
 * Everything there is to choose about a Macintosh. What is changed is kept as
 * it is changed, and used the next time it is turned on.
 */
class SetupActivity : DeskActivity() {
    private lateinit var page: Page
    private lateinit var id: String

    private val setup get() = Emulator.setups[id]
    private val isOn get() = Emulator.running?.id == id

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        id = intent.getStringExtra(EXTRA_ID).orEmpty()
        page = Page(this, setup?.name.orEmpty(), ::leave)
        onBackInvokedDispatcherOrNull()
    }

    /** Going back asks whether to restart, however it is asked for. */
    private fun onBackInvokedDispatcherOrNull() {
        if (android.os.Build.VERSION.SDK_INT >= 33) {
            onBackInvokedDispatcher.registerOnBackInvokedCallback(0, ::leave)
        }
    }

    @Deprecated("What there is before Android 13")
    override fun onBackPressed() = leave()

    /** What it was started with is not what it has now. */
    private fun waitsForRestart(): Boolean {
        val setup = setup ?: return false
        val had = if (isOn) Emulator.running else Emulator.leftAs(setup)
        return had != null && had.copy(name = "") != setup.copy(name = "")
    }

    private fun leave() {
        if (!waitsForRestart()) return finish()
        android.app.AlertDialog.Builder(this)
            .setTitle(R.string.restart_question)
            .setMessage(R.string.changed_message)
            .setPositiveButton(R.string.restart) { _, _ -> start() }
            .setNegativeButton(R.string.later) { _, _ -> finish() }
            .show()
    }

    /** Starts it, or goes back to it, with what has been changed. */
    private fun start() {
        val setup = setup ?: return
        val isStale = waitsForRestart()
        when {
            isOn && !Emulator.isStarting && (Emulator.machine == null || isStale) -> Emulator.restart()
            !isOn && isStale -> Emulator.forgetState(setup)
        }
        open(setup) { finish() }
    }

    private fun change(changed: Setup) {
        Emulator.setups.put(changed)
        onMachineChanged()
    }

    /** A name that only says the model goes on saying it. */
    private fun changeModel(setup: Setup, model: Model): Setup {
        val isOwnName = !Regex(Regex.escape(setup.model.label) + "( \\d+)?").matches(setup.name)
        val name = if (isOwnName || model == setup.model) setup.name else Emulator.setups.freeName(model.label)
        return setup.with(model).copy(name = name)
    }

    override fun onMachineChanged() {
        val setup = setup ?: return finish()
        page.title.text = setup.name
        page.content.removeAllViews()
        page.content.show(setup)
    }

    private fun LinearLayout.show(setup: Setup) {
        val model = setup.model
        val isAsleep = Emulator.isAsleep(setup)
        val isOnOrAsleep = isOn || isAsleep

        buttons(textButton(
            getString(
                when {
                    !isAsleep && Emulator.machine == null || !isOnOrAsleep -> R.string.start
                    waitsForRestart() -> R.string.restart_to_use
                    else -> R.string.go_back_to_it
                }
            ), true
        ) { this@SetupActivity.start() })

        heading(R.string.the_machine)
        card {
            row(getString(R.string.name), setup.name) {
                askForName(R.string.name, setup.name) { change(setup.copy(name = it)) }
            }
            row(getString(R.string.model), model.label) {
                chooseModel(this@SetupActivity, model) { change(changeModel(setup, it)) }
            }
            if (model.ramKb.size > 1) {
                row(getString(R.string.memory), memoryOf(setup.ramKb)) {
                    choose(R.string.memory, model.ramKb.map { it to memoryOf(it) }, setup.ramKb) {
                        change(setup.copy(ramKb = it))
                    }
                }
            } else {
                row(
                    getString(R.string.memory), getString(R.string.memory_fixed, memoryOf(setup.ramKb)),
                    isEnabled = false,
                )
            }
        }

        showDisks(setup)

        heading(R.string.how_it_runs)
        card {
            val speed = speeds.firstOrNull { it.first == setup.speed } ?: speeds[0]
            row(getString(R.string.speed), getString(speed.second)) {
                choose(R.string.speed, speeds.map { it.first to getString(it.second) }, setup.speed) {
                    change(setup.copy(speed = it))
                }
            }
            row(getString(R.string.date), dateOf(setup)) { chooseDate(setup) }
            switchRow(R.string.clipboard, R.string.clipboard_about, setup.clipboard) {
                change(setup.copy(clipboard = it))
            }
            switchRow(R.string.printer, R.string.printer_about, setup.printer) {
                change(setup.copy(printer = it))
            }
        }

        heading(R.string.network)
        card {
            val network = appleTalkNetworks.firstOrNull { it.first == setup.appleTalk } ?: appleTalkNetworks[0]
            val isForced = setup.sharesFolder && setup.appleTalk.isEmpty()
            row(
                getString(R.string.appletalk),
                getString(if (isForced) R.string.network_for_folder else network.second),
            ) {
                choose(
                    R.string.appletalk, appleTalkNetworks.map { it.first to getString(it.second) }, setup.appleTalk
                ) { change(setup.copy(appleTalk = it)) }
            }
            switchRow(R.string.shared_folder, R.string.shared_folder_about, setup.sharesFolder) {
                change(setup.copy(sharesFolder = it))
            }
            val hasRoom = setup.ethernet || setup.hardDisks.size < Setup.MAX_HARD_DISKS
            switchRow(
                R.string.ethernet,
                when {
                    !model.hasScsi -> R.string.no_scsi
                    !hasRoom -> R.string.no_room_for_ethernet
                    else -> R.string.ethernet_about
                },
                setup.ethernet && model.hasScsi, isEnabled = model.hasScsi && hasRoom,
            ) { change(setup.copy(ethernet = it)) }
        }

        heading(R.string.rom)
        card {
            val hasRom = Emulator.hasRom(model)
            row(
                getString(if (model.takes800K) R.string.rom_plus else R.string.rom_64k),
                getString(if (hasRom) R.string.rom_here else R.string.rom_to_download),
            ) {
                val actions = listOf(
                    Action(R.string.rom_file) { pickRom(model) },
                    Action(R.string.rom_forget, if (hasRom) null else R.string.rom_to_download) {
                        runCatching { Emulator.forgetRom(model) }.onFailure { onError(it.message.orEmpty()) }
                        onMachineChanged()
                    },
                )
                menu(getString(R.string.rom), actions)
            }
        }

        heading(R.string.this_macintosh)
        card {
            row(getString(R.string.duplicate), getString(R.string.duplicate_about)) {
                val copy = setup.copy(
                    id = Setup.new("", model).id, name = Emulator.setups.freeName(setup.name)
                )
                Emulator.setups.put(copy)
                startActivity(intent(this@SetupActivity, copy))
                finish()
            }
            row(
                getString(R.string.forget_pram),
                getString(if (isOnOrAsleep) R.string.turn_off_first else R.string.forget_pram_about),
                isEnabled = !isOnOrAsleep,
            ) {
                pram(setup).delete()
                onMessage(getString(R.string.pram_forgotten))
            }
            row(
                getString(R.string.delete),
                getString(if (isOn) R.string.turn_off_first else R.string.delete_setup_about), isEnabled = !isOn,
            ) {
                confirm(
                    getString(R.string.delete_question, setup.name), R.string.delete_setup_message, R.string.delete,
                ) {
                    pram(setup).delete()
                    Emulator.forgetState(setup)
                    Emulator.setups.remove(setup)
                    finish()
                }
            }
        }
    }

    private fun pram(setup: Setup) = File(filesDir, setup.pramFile)

    // The disks

    private fun LinearLayout.showDisks(setup: Setup) {
        val disks = Emulator.disks().associateBy { it.id }
        val model = setup.model

        heading(R.string.disks)
        card {
            for (drive in 0 until Setup.MAX_DISKETTES) {
                val file = setup.diskettes.getOrNull(drive)
                val disk = disks[file]
                // They are filled in order, so the second waits for the first
                val canFill = drive <= setup.diskettes.size
                row(
                    getString(if (drive == 0) R.string.internal_drive else R.string.external_drive),
                    when {
                        file != null && disk == null -> getString(R.string.disk_missing)
                        disk != null && !disk.fits(model) -> getString(R.string.does_not_fit, disk.name)
                        disk != null -> disk.name
                        drive == 0 && setup.attachedHardDisks.isEmpty() ->
                            getString(R.string.starts_with_built_in, model.firstDiskette)
                        !canFill -> getString(R.string.internal_first)
                        else -> getString(R.string.empty)
                    },
                    R.drawable.ic_disks,
                    isWarning = file != null && (disk == null || !disk.fits(model)),
                    isEnabled = file != null || canFill,
                ) {
                    when {
                        file != null -> menu(disk?.name.orEmpty(), listOf(
                            Action(R.string.change_diskette) { fillDrive(setup, drive) },
                            Action(R.string.take_out) { change(setup.copy(diskettes = setup.diskettes - file)) },
                        ))
                        else -> fillDrive(setup, drive)
                    }
                }
            }
            for ((at, file) in setup.hardDisks.withIndex()) {
                val disk = disks[file]
                row(
                    disk?.name ?: file,
                    if (disk == null) getString(R.string.disk_missing)
                    else getString(R.string.hard_disk_detail, disk.size, at),
                    R.drawable.ic_hard_disk,
                    isWarning = disk == null,
                    isEnabled = model.hasScsi,
                ) { showHardDisk(setup, file, disk?.name ?: file) }
            }
            val hasRoom = setup.hardDisks.size < setup.hardDiskRoom
            row(
                getString(R.string.add_hard_disk),
                when {
                    !model.hasScsi -> getString(R.string.no_scsi)
                    !hasRoom -> getString(R.string.no_room_for_disks)
                    else -> null
                },
                R.drawable.ic_add,
                isEnabled = model.hasScsi && hasRoom,
            ) {
                chooseDisk(
                    R.string.add_hard_disk, false, model,
                    { if (it.id in setup.hardDisks) R.string.connected else null },
                ) {
                    change(setup.copy(hardDisks = setup.hardDisks + it.id))
                }
            }
        }
        note(
            getString(
                when {
                    !model.hasScsi && setup.hardDisks.isNotEmpty() -> R.string.about_no_scsi_kept
                    !model.hasScsi -> R.string.about_no_scsi
                    setup.hardDisks.size > 1 -> R.string.about_startup_several
                    else -> R.string.about_startup
                }
            )
        )
    }

    private fun fillDrive(setup: Setup, drive: Int) = chooseDisk(
        if (drive == 0) R.string.internal_drive else R.string.external_drive, true,
        setup.model,
        {
            when (setup.diskettes.indexOf(it.id)) {
                0 -> R.string.in_internal
                1 -> R.string.in_external
                else -> null
            }
        },
    ) { disk ->
        val diskettes = setup.diskettes.toMutableList()
        if (drive < diskettes.size) diskettes[drive] = disk.id else diskettes += disk.id
        change(setup.copy(diskettes = diskettes))
    }

    private fun showHardDisk(setup: Setup, file: String, name: String) {
        val isLast = file == setup.hardDisks.last()
        val actions = listOf(
            Action(R.string.start_from_it, if (isLast) R.string.is_first else null) {
                change(setup.copy(hardDisks = setup.hardDisks - file + file))
            },
            Action(R.string.take_off) { change(setup.copy(hardDisks = setup.hardDisks - file)) },
        )
        menu(name, actions)
    }

    // The date

    private fun dateOf(setup: Setup) =
        if (setup.startDate.isEmpty()) getString(R.string.date_today)
        else LocalDate.parse(setup.startDate).format(DateTimeFormatter.ofLocalizedDate(FormatStyle.LONG))

    private fun chooseDate(setup: Setup) {
        fun another() {
            val from = setup.startDate.ifEmpty { "1987-03-02" }.let(LocalDate::parse)
            DatePickerDialog(this, { _, year, month, day ->
                change(setup.copy(startDate = LocalDate.of(year, month + 1, day).toString()))
            }, from.year, from.monthValue - 1, from.dayOfMonth).apply {
                // What the clock of a Macintosh counts from, and to
                datePicker.minDate = millisOf(LocalDate.of(1984, 1, 1))
                datePicker.maxDate = millisOf(LocalDate.of(2039, 12, 31))
            }.show()
        }
        menu(getString(R.string.date), listOf(
            Action(R.string.date_today) { change(setup.copy(startDate = "")) },
            Action(R.string.date_other) { another() },
        ))
    }

    private fun millisOf(date: LocalDate) =
        date.atStartOfDay(java.time.ZoneId.systemDefault()).toInstant().toEpochMilli()

    companion object {
        private const val EXTRA_ID = "setup"

        fun intent(context: Context, setup: Setup): Intent =
            Intent(context, SetupActivity::class.java).putExtra(EXTRA_ID, setup.id)
    }
}

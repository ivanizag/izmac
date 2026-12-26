package org.izaguirre.izmac

import android.content.SharedPreferences
import org.izaguirre.izmac.bridge.Bridge
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

/** One of the machines izmac can be, and what its choices are. */
enum class Model(
    val option: String,
    val label: String,
    val about: Int,
    val ramKb: List<Int>,
    val hasScsi: Boolean,
    val takes800K: Boolean,
    /** What it starts with when it is given no disk. */
    val firstDiskette: String,
) {
    PLUS("plus", "Macintosh Plus", R.string.about_plus, listOf(1024, 4096), true, true, MACPAINT),
    M512KE("512ke", "Macintosh 512Ke", R.string.about_512ke, listOf(512), false, true, MACPAINT),
    M512K("512k", "Macintosh 512K", R.string.about_512k, listOf(512), false, false, MACWRITE),
    M128K("128k", "Macintosh 128K", R.string.about_128k, listOf(128), false, false, MACWRITE);

    companion object {
        fun of(option: String) = entries.firstOrNull { it.option == option } ?: PLUS
    }
}

const val MACPAINT = "MacPaint 1.5"
const val MACWRITE = "MacWrite and MacPaint 1.0"

/**
 * A Macintosh of the user's: what the other frontends are told with options on
 * the command line, with a name. The disks are the names of their files.
 */
data class Setup(
    val id: String,
    val name: String,
    val model: Model,
    val ramKb: Int = model.ramKb[0],
    val diskettes: List<String> = emptyList(),
    val hardDisks: List<String> = emptyList(),
    val appleTalk: String = "",
    val sharesFolder: Boolean = false,
    val ethernet: Boolean = false,
    val printer: Boolean = true,
    val speed: String = "plus",
    val startDate: String = "",
    val clipboard: Boolean = true,
) {
    /** The disks it has in, which for a model with no SCSI port are fewer. */
    val attachedHardDisks get() = if (model.hasScsi) hardDisks else emptyList()

    /** How many hard disks fit: seven, and the Ethernet adapter is one more. */
    val hardDiskRoom get() = if (ethernet) MAX_HARD_DISKS - 1 else MAX_HARD_DISKS

    val pramFile get() = "pram_$id.bin"

    /** Where it is left when it is on and the application is not. */
    val stateFile get() = "state_$id.bin"

    /** The diskettes it starts with, the built in one if it has nothing else. */
    val startupDisks: Set<String>
        get() = (diskettes + attachedHardDisks).toSet().ifEmpty {
            Disk.builtIn.filterValues { it == model.firstDiskette }.keys
        }

    /** With another model, and the memory that goes with it. */
    fun with(other: Model) = copy(
        model = other,
        ramKb = if (ramKb in other.ramKb) ramKb else other.ramKb[0],
    )

    fun with(file: String, renamed: String?) = copy(
        diskettes = diskettes.mapNotNull { if (it == file) renamed else it },
        hardDisks = hardDisks.mapNotNull { if (it == file) renamed else it },
    )

    fun toJson(): JSONObject = JSONObject()
        .put("id", id).put("name", name).put("model", model.option).put("ram", ramKb)
        .put("diskettes", JSONArray(diskettes)).put("hardDisks", JSONArray(hardDisks))
        .put("appleTalk", appleTalk).put("shares", sharesFolder).put("ethernet", ethernet)
        .put("printer", printer).put("speed", speed).put("startDate", startDate)
        .put("clipboard", clipboard)

    companion object {
        const val MAX_HARD_DISKS = 7
        const val MAX_DISKETTES = 2

        fun new(name: String, model: Model) = Setup(UUID.randomUUID().toString(), name, model)

        fun fromJson(json: JSONObject): Setup {
            val model = Model.of(json.optString("model"))
            fun strings(key: String) = json.optJSONArray(key)
                ?.let { array -> (0 until array.length()).map(array::getString) }.orEmpty()
            return Setup(
                id = json.getString("id"),
                name = json.getString("name"),
                model = model,
                ramKb = json.optInt("ram").takeIf { it in model.ramKb } ?: model.ramKb[0],
                diskettes = strings("diskettes").take(MAX_DISKETTES),
                hardDisks = strings("hardDisks").take(MAX_HARD_DISKS),
                appleTalk = json.optString("appleTalk"),
                sharesFolder = json.optBoolean("shares"),
                ethernet = json.optBoolean("ethernet"),
                printer = json.optBoolean("printer", true),
                speed = json.optString("speed", "plus"),
                startDate = json.optString("startDate"),
                clipboard = json.optBoolean("clipboard", true),
            )
        }
    }
}

/** The Macintoshes there are, kept in the settings of the application. */
class Setups(private val settings: SharedPreferences) {
    private val setups = mutableListOf<Setup>()

    init {
        val saved = settings.getString(KEY, null)
        if (saved == null) {
            // One to begin with, and one to see where it all started
            setups += Setup.new(Model.PLUS.label, Model.PLUS)
            setups += Setup.new(Model.M128K.label, Model.M128K)
            save()
        } else {
            val array = JSONArray(saved)
            for (i in 0 until array.length()) setups += Setup.fromJson(array.getJSONObject(i))
        }
    }

    val all: List<Setup> get() = setups

    operator fun get(id: String?) = setups.firstOrNull { it.id == id }

    /** Adds a Macintosh, or changes the one with its id. */
    fun put(setup: Setup) {
        val at = setups.indexOfFirst { it.id == setup.id }
        if (at < 0) setups += setup else setups[at] = setup
        save()
    }

    fun remove(setup: Setup) {
        setups.removeAll { it.id == setup.id }
        save()
    }

    fun using(file: String) = setups.filter { file in it.diskettes || file in it.hardDisks }

    /** A name that no other has, by adding a number to it. */
    fun freeName(name: String): String = generateSequence(1) { it + 1 }
        .map { if (it == 1) name else "$name $it" }
        .first { wanted -> setups.none { it.name == wanted } }

    /** A disk has another name, or none if it was deleted. */
    fun renameDisk(file: String, renamed: String?) {
        setups.replaceAll { it.with(file, renamed) }
        save()
    }

    private fun save() {
        val array = JSONArray()
        setups.forEach { array.put(it.toJson()) }
        settings.edit().putString(KEY, array.toString()).apply()
    }

    private companion object {
        const val KEY = "setups"
    }
}

/** The networks AppleTalk can be on, by the option of each. */
val appleTalkNetworks = listOf(
    "" to R.string.network_off,
    Bridge.AppleTalkLocal to R.string.network_local,
    Bridge.AppleTalkUDP to R.string.network_wifi,
)

/** The speeds, the first the one of the real machine, 7.8336 MHz. */
val speeds = listOf(
    "plus" to R.string.speed_1,
    "15.6672" to R.string.speed_2,
    "31.3344" to R.string.speed_4,
    "full" to R.string.speed_full,
)

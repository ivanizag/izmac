package org.izaguirre.izmac

import org.izaguirre.izmac.bridge.Bridge
import org.json.JSONArray

/** Something there is to download, on one or more disks. */
data class Software(
    val name: String,
    val group: String,
    val about: String,
    val disks: List<String>,
    val isDiskette: Boolean,
    val sizeKb: Long,
    val activity: String,
    /** Whether it is packed in a way only a computer can undo. */
    val needsUnar: Boolean,
    val source: String,
    val sourceUrl: String,
    val downloadKb: Long,
    val format: String,
) {
    val size: String get() = sizeOf(sizeKb).let { if (disks.size > 1) "${disks.size} × $it" else it }

    fun fits(model: Model) = fits(model, isDiskette, sizeKb)

    companion object {
        /** What a disk was downloaded as, told by its name. */
        fun of(disk: Disk) = all.firstOrNull { disk.name in it.disks }

        /** The page of the documentation about a disk, if it is one of these. */
        fun activityOf(disk: Disk) = when (disk.name) {
            MACPAINT -> "macpaint"
            MACWRITE -> "macintosh-128k"
            else -> of(disk)?.activity
        }

        /** All there is, which the bridge knows. */
        val all by lazy {
            val list = JSONArray(Bridge.catalogue())
            List(list.length()) { i ->
                val one = list.getJSONObject(i)
                val disks = one.getJSONArray("disks")
                Software(
                    one.getString("name"), one.getString("group"), one.getString("about"),
                    List(disks.length(), disks::getString),
                    one.getBoolean("isDiskette"), one.getLong("sizeKb"),
                    one.getString("activity"), one.getBoolean("needsUnar"),
                    one.getString("source"), one.getString("sourceUrl"),
                    one.getLong("downloadKb"), one.getString("format"),
                )
            }
        }
    }
}

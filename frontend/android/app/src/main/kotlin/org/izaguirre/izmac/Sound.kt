package org.izaguirre.izmac

import android.media.AudioAttributes
import android.media.AudioFormat
import android.media.AudioTrack
import org.izaguirre.izmac.bridge.Bridge
import org.izaguirre.izmac.bridge.Machine
import java.nio.ByteBuffer
import java.nio.ByteOrder
import kotlin.concurrent.thread

/** The speaker of the machine, played on a thread that waits for the device. */
class Sound(private val machine: Machine) {
    private val rate = Bridge.SampleRate.toInt()

    private val track = AudioTrack.Builder()
        .setAudioAttributes(
            AudioAttributes.Builder()
                .setUsage(AudioAttributes.USAGE_GAME)
                .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION)
                .build()
        )
        .setAudioFormat(
            AudioFormat.Builder()
                .setEncoding(AudioFormat.ENCODING_PCM_FLOAT)
                .setSampleRate(rate)
                .setChannelMask(AudioFormat.CHANNEL_OUT_MONO)
                .build()
        )
        .setPerformanceMode(AudioTrack.PERFORMANCE_MODE_LOW_LATENCY)
        .setBufferSizeInBytes(
            // A twentieth of a second, unless the device wants more
            maxOf(
                rate / 20 * BYTES_PER_SAMPLE,
                AudioTrack.getMinBufferSize(
                    rate, AudioFormat.CHANNEL_OUT_MONO, AudioFormat.ENCODING_PCM_FLOAT
                ),
            )
        )
        .build()

    @Volatile
    private var isPlaying = false
    private var player: Thread? = null

    fun start() {
        isPlaying = true
        track.play()
        player = thread(name = "izmac sound", priority = Thread.MAX_PRIORITY) {
            val samples = ByteArray(rate / 100 * BYTES_PER_SAMPLE)
            val buffer = ByteBuffer.wrap(samples).order(ByteOrder.LITTLE_ENDIAN)
            while (isPlaying) {
                machine.readSound(samples)
                buffer.clear()
                if (track.write(buffer, samples.size, AudioTrack.WRITE_BLOCKING) < 0) break
            }
        }
    }

    fun stop() {
        isPlaying = false
        track.pause()
        track.flush()
        player?.join()
        track.release()
    }

    private companion object {
        const val BYTES_PER_SAMPLE = 4
    }
}

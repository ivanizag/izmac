import java.io.File

plugins {
    id("com.android.application")
}

val oldestAndroid = 30

android {
    namespace = "org.izaguirre.izmac"
    compileSdk = 36
    buildToolsVersion = "36.0.0"
    ndkVersion = "29.0.14206865"

    defaultConfig {
        applicationId = "org.izaguirre.izmac"
        minSdk = oldestAndroid
        targetSdk = 36
        versionCode = 1
        versionName = "1.0"
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

/*
The machine is the Go of the rest of the repository. gomobile, at the version go.mod pins, turns the bridge package into a
library for Android with the Java classes to call it, and the application takes
that as any other.
*/
val izmac = rootDir.resolve("../..")
val goTools = layout.buildDirectory.dir("go/bin")
val goLibrary = layout.buildDirectory.file("go/izmac.aar")

val buildGoTools = tasks.register<Exec>("buildGoTools") {
    description = "Builds gomobile and gobind"
    workingDir = rootDir
    inputs.files(rootDir.resolve("go.mod"), rootDir.resolve("go.sum"))
    outputs.dir(goTools)
    commandLine(
        "go", "build", "-o", goTools.get().asFile.path + File.separator,
        "golang.org/x/mobile/cmd/gomobile", "golang.org/x/mobile/cmd/gobind",
    )
}

val bindGo = tasks.register<Exec>("bindGo") {
    description = "Builds the emulator as an Android library"
    dependsOn(buildGoTools)
    workingDir = rootDir
    inputs.files(rootDir.resolve("go.mod"), rootDir.resolve("go.sum"))
    inputs.files(fileTree(rootDir.resolve("bridge")) {
        include("*.go")
        exclude("*_test.go")
    })
    // With what izmac embeds, as its SCSI driver
    inputs.files(fileTree(izmac) {
        include("**/*.go", "go.mod", "go.sum", "storage/scsidriver/scsidriver.bin")
        exclude("**/*_test.go", "frontend/macebiten/**", "frontend/headless/**", "frontend/android/**")
    })
    outputs.file(goLibrary)

    val sdk = androidComponents.sdkComponents
    environment("ANDROID_HOME", sdk.sdkDirectory.get().asFile.path)
    environment("ANDROID_NDK_HOME", sdk.ndkDirectory.get().asFile.path)
    // gomobile looks for gobind, and for the javac of the JDK Gradle runs on
    environment(
        "PATH",
        listOf(
            goTools.get().asFile.path,
            File(System.getProperty("java.home"), "bin").path,
            System.getenv("PATH"),
        ).joinToString(File.pathSeparator),
    )
    commandLine(
        goTools.get().asFile.resolve("gomobile").path, "bind",
        "-target=android/arm64,android/amd64", "-androidapi=$oldestAndroid",
        "-javapkg=org.izaguirre.izmac", "-trimpath", "-ldflags=-s -w",
        "-o", goLibrary.get().asFile.path,
        "github.com/ivanizag/izmac/frontend/android/bridge",
    )
}

dependencies {
    implementation(files(goLibrary).builtBy(bindGo))
}

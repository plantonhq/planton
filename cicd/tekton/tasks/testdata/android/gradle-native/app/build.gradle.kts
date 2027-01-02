plugins {
    id("com.android.application")
}

android {
    namespace = "ai.planton.e2e.nativeapp"
    compileSdk = 36

    defaultConfig {
        applicationId = "ai.planton.e2e.nativeapp"
        minSdk = 24
        targetSdk = 36
        // Planton numbers every build; the team's own builds fall back to 1.
        versionCode = System.getenv("PLANTON_VERSION_CODE")?.toInt() ?: 1
        versionName = "3.1.4"
        // A CI-style release key, named by environment variables the team's
        // own pipeline sets. Planton's build sets none of them, so without
        // its init script AGP would refuse to sign with a keystore that is
        // not there.
        signingConfig = signingConfigs.create("release") {
            storeFile = file(System.getenv("UPLOAD_KEYSTORE") ?: "upload-keystore.jks")
            storePassword = System.getenv("UPLOAD_STORE_PASSWORD") ?: "unset"
            keyAlias = System.getenv("UPLOAD_KEY_ALIAS") ?: "upload"
            keyPassword = System.getenv("UPLOAD_KEY_PASSWORD") ?: "unset"
        }
    }

    flavorDimensions += "tier"
    productFlavors {
        create("free") {
            dimension = "tier"
            applicationIdSuffix = ".free"
        }
        create("paid") {
            dimension = "tier"
            signingConfig = signingConfigs.getByName("release")
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"))
            signingConfig = signingConfigs.getByName("release")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

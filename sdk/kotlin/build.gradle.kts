plugins {
    kotlin("jvm") version "2.5.0"
    id("com.vanniktech.maven.publish") version "0.37.0"
    jacoco
}

group = "com.anyvali"
version = "0.2.7" // x-release-please-version

repositories {
    mavenCentral()
}

dependencies {
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.13.0")

    testImplementation(kotlin("test"))
    testImplementation("org.junit.jupiter:junit-jupiter:6.1.3")
    testRuntimeOnly("org.junit.platform:junit-platform-launcher")
}

val runtimeModules = configurations.runtimeClasspath.map { config ->
    config.allDependencies.map { "${it.group}:${it.name}" }.toSet()
}

tasks.test {
    inputs.property("runtimeModules", runtimeModules)
    doFirst {
        check(runtimeModules.get() == setOf(
            "org.jetbrains.kotlin:kotlin-stdlib",
            "org.jetbrains.kotlinx:kotlinx-serialization-json",
        )) { "Review Kotlin runtime dependencies: ${runtimeModules.get()}" }
    }
    useJUnitPlatform()
    finalizedBy(tasks.jacocoTestReport)
}

tasks.jacocoTestReport {
    dependsOn(tasks.test)
    reports {
        xml.required.set(true)
        html.required.set(false)
    }
}

kotlin {
    jvmToolchain(21)
}

mavenPublishing {
    publishToMavenCentral()
    signAllPublications()

    coordinates("com.anyvali", "anyvali-kotlin", version.toString())

    pom {
        name.set("AnyVali Kotlin SDK")
        description.set("Portable schema validation for Kotlin")
        url.set("https://anyvali.com")

        licenses {
            license {
                name.set("MIT")
                url.set("https://opensource.org/licenses/MIT")
            }
        }

        developers {
            developer {
                name.set("AnyVali Contributors")
                email.set("hello@anyvali.com")
            }
        }

        scm {
            connection.set("scm:git:https://github.com/BetterCorp/AnyVali.git")
            developerConnection.set("scm:git:ssh://git@github.com/BetterCorp/AnyVali.git")
            url.set("https://github.com/BetterCorp/AnyVali")
        }
    }
}

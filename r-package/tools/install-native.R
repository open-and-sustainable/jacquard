version <- read.dcf("DESCRIPTION", fields = "Version")[[1L]]
system <- unname(Sys.info()[["sysname"]])
arch <- tolower(R.version$arch)
arch <- if (arch %in% c("x86_64", "amd64")) "amd64" else if (arch %in% c("aarch64", "arm64")) "arm64" else ""
if (!system %in% c("Linux", "Darwin", "Windows") || !nzchar(arch) || (system == "Windows" && arch != "amd64")) stop("Unsupported Jacquard platform")
suffix <- switch(system, Linux = "so", Darwin = "dylib", Windows = "dll")
filename <- paste0("jacquard_", tolower(system), "_", arch, ".", suffix)
dir.create(file.path("inst", "native"), recursive = TRUE, showWarnings = FALSE)
target <- file.path("inst", "native", filename)
override <- Sys.getenv("JACQUARD_LIBRARY_PATH", unset = "")
if (nzchar(override)) {
    if (!file.copy(override, target, overwrite = TRUE)) stop("Cannot copy JACQUARD_LIBRARY_PATH")
} else if (!file.exists(target)) {
    url <- paste0("https://github.com/open-and-sustainable/jacquard/releases/download/v", version, "/", filename)
    checksum_file <- tempfile()
    download.file(paste0(url, ".sha256"), checksum_file, mode = "wb", quiet = TRUE)
    expected <- strsplit(readLines(checksum_file, warn = FALSE)[[1L]], "[[:space:]]+")[[1L]][[1L]]
    if (!grepl("^[0-9a-f]{64}$", expected)) stop("Invalid native-library checksum")
    temporary <- tempfile()
    download.file(url, temporary, mode = "wb", quiet = TRUE)
    actual <- digest::digest(file = temporary, algo = "sha256", serialize = FALSE)
    if (!identical(actual, expected)) { unlink(temporary); stop("Native-library checksum mismatch") }
    if (!file.copy(temporary, target, overwrite = TRUE)) stop("Cannot install native library")
    unlink(c(temporary, checksum_file))
}

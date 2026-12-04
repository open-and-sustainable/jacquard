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
    install_native <- function() {
        base <- Sys.getenv("JACQUARD_RELEASE_BASE_URL", unset =
            "https://github.com/open-and-sustainable/jacquard/releases/download")
        url <- paste0(sub("/+$", "", base), "/v", version, "/", filename)
        staging <- tempfile(tmpdir = dirname(target))
        dir.create(staging)
        on.exit(unlink(staging, recursive = TRUE))
        checksum_file <- file.path(staging, "sha256")
        download.file(paste0(url, ".sha256"), checksum_file, mode = "wb", quiet = TRUE)
        expected <- scan(checksum_file, what = character(), nmax = 1L, quiet = TRUE)
        if (length(expected) != 1L || !grepl("^[0-9a-f]{64}$", expected)) stop("Invalid native-library checksum")
        temporary <- file.path(staging, filename)
        download.file(url, temporary, mode = "wb", quiet = TRUE)
        actual <- digest::digest(file = temporary, algo = "sha256", serialize = FALSE)
        if (!identical(actual, expected)) stop("Native-library checksum mismatch")
        if (!file.rename(temporary, target)) stop("Cannot install native library")
    }
    install_native()
}

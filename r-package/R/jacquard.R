.native <- new.env(parent = emptyenv())

.native_name <- function() {
    system <- unname(Sys.info()[["sysname"]])
    architecture <- tolower(R.version$arch)
    architecture <- if (architecture %in% c("x86_64", "amd64")) "amd64" else if (architecture %in% c("aarch64", "arm64")) "arm64" else ""
    if (!system %in% c("Linux", "Darwin", "Windows") || !nzchar(architecture) || (system == "Windows" && architecture != "amd64")) {
        stop("Unsupported Jacquard platform: ", system, "/", R.version$arch)
    }
    suffix <- switch(system, Linux = "so", Darwin = "dylib", Windows = "dll")
    paste0("jacquard_", tolower(system), "_", architecture, ".", suffix)
}

.call_native <- function(symbol, request) {
    if (!is.character(request) || length(request) != 1L || is.na(request)) stop("JSON input must be one non-NA string")
    if (is.null(.native$dll)) {
        path <- Sys.getenv("JACQUARD_LIBRARY_PATH", unset = "")
        if (!nzchar(path)) path <- system.file("native", .native_name(), package = "jacquard")
        if (!nzchar(path) || !file.exists(path)) stop("Jacquard native library is missing; reinstall the matching binary package or set JACQUARD_LIBRARY_PATH")
        .native$dll <- dyn.load(normalizePath(path), local = TRUE)
        .native$free <- getNativeSymbolInfo("FreeCString", PACKAGE = .native$dll)$address
    }
    address <- getNativeSymbolInfo(symbol, PACKAGE = .native$dll)$address
    .Call(C_jacquard_call, address, .native$free, enc2utf8(request))
}

.request <- function(value) {
    if (is.character(value) && length(value) == 1L) return(value)
    if (!is.list(value)) stop("request must be a list or JSON string")
    as.character(jsonlite::toJSON(value, auto_unbox = TRUE, null = "null", digits = NA))
}

.parse <- function(value) {
    # jsonlite's bigint option covers signed 64-bit integers. Quote every unsafe
    # integer token before parsing so arbitrary-precision native results survive
    # as decimal strings too. Match JSON strings first to leave their text intact.
    tokens <- gregexpr('"[^"\\\\]*(?:\\\\.[^"\\\\]*)*"|-?(?:0|[1-9][0-9]*)(?:\\.[0-9]+)?(?:[eE][+-]?[0-9]+)?', value, perl = TRUE)
    values <- regmatches(value, tokens)[[1L]]
    values <- vapply(values, function(token) {
        if (!grepl("^-?[0-9]+$", token)) return(token)
        digits <- sub("^-", "", token)
        if (nchar(digits) > 16L || (nchar(digits) == 16L && digits > "9007199254740992")) paste0('"', token, '"') else token
    }, character(1L), USE.NAMES = FALSE)
    regmatches(value, tokens) <- list(values)
    jsonlite::fromJSON(value, simplifyVector = FALSE, bigint_as_char = TRUE)
}

.report <- function(value) {
    result <- .parse(value)
    if (!isTRUE(result$ok)) {
        error <- structure(list(message = paste0(result$error$code, ": ", result$error$message),
            call = NULL, code = result$error$code), class = c("jacquard_error", "error", "condition"))
        stop(error)
    }
    result$report
}

#' Verify documentary evidence for extracted claims.
#' @param request A request list or UTF-8 JSON string.
#' @return A report list. Large integers are retained as decimal strings.
#' @export
check <- function(request) .report(check_json(.request(request)))

#' Audit filtering by item size.
#' @param request An audit list or UTF-8 JSON string.
#' @return A report list, including all cutoffs and cells.
#' @export
audit_sizes <- function(request) .report(audit_sizes_json(.request(request)))

#' Return the exact native JSON evidence verification envelope.
#' @param request A UTF-8 JSON string.
#' @return The unchanged JSON envelope with ok and report or error.
#' @export
check_json <- function(request) .call_native("RunCheck", request)

#' Return the exact native JSON audit envelope.
#' @param request A UTF-8 JSON string.
#' @return The unchanged JSON envelope with ok and report or error.
#' @export
audit_sizes_json <- function(request) .call_native("RunAuditSizes", request)

.validation <- function(fun, request) {
    result <- .parse(fun(.request(request)))
    if (!is.null(result$error)) stop(result$error)
    result
}

#' Validate a verification request's JSON structure.
#' @export
validate_input <- function(request) .validation(validate_input_json, request)
#' Validate a verification report's JSON structure.
#' @export
validate_output <- function(request) .validation(validate_output_json, request)
#' Validate an audit request's JSON structure.
#' @export
validate_funnel_input <- function(request) .validation(validate_funnel_input_json, request)
#' Validate an audit report's JSON structure.
#' @export
validate_funnel_output <- function(request) .validation(validate_funnel_output_json, request)
#' Return a verification request's exact JSON validation result.
#' @export
validate_input_json <- function(request) .call_native("RunValidationInput", request)
#' Return a verification report's exact JSON validation result.
#' @export
validate_output_json <- function(request) .call_native("RunValidationOutput", request)
#' Return an audit request's exact JSON validation result.
#' @export
validate_funnel_input_json <- function(request) .call_native("RunValidationFunnelInput", request)
#' Return an audit report's exact JSON validation result.
#' @export
validate_funnel_output_json <- function(request) .call_native("RunValidationFunnelOutput", request)

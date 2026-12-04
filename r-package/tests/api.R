library(jacquard)

fixtures <- Sys.getenv("JACQUARD_FIXTURES", unset = "fixtures")

request <- '{"document":{"document_id":"smoke","language":"en","text":"Three volunteers attended."},"extraction":{"participants":{"value":3,"qualification":"exact","evidence":"Three volunteers attended."}},"contract":{"id":"counts","language_table":"en","schema":true,"claims":[{"path":"#/participants","kind":"count"}]}}'
stopifnot(validate_input(request)$valid, check(request)$summary$supported == 1L)

# Repository CI also supplies the full cross-language fixture suite.
if (dir.exists(fixtures) || nzchar(Sys.getenv("JACQUARD_FIXTURES"))) {
    fixture <- function(name) paste(readLines(file.path(fixtures, paste0(name, ".json")), warn = FALSE, encoding = "UTF-8"), collapse = "\n")
    parse <- function(text) jsonlite::fromJSON(text, simplifyVector = FALSE, bigint_as_char = TRUE)
    canonical <- function(value) {
        if (!is.list(value)) return(value)
        if (!is.null(names(value))) value <- value[order(names(value))]
        lapply(value, canonical)
    }
    equal <- function(actual, expected) {
        difference <- all.equal(canonical(actual), canonical(expected))
        if (!isTRUE(difference)) stop(paste(difference, collapse = "; "))
    }

    for (pair in list(c("check", "check_input", "check_output"), c("audit_sizes", "funnel_input", "funnel_output"))) {
        operation <- getExportedValue("jacquard", pair[[1L]])
        report <- operation(fixture(pair[[2L]]))
        expected <- parse(fixture(pair[[3L]]))
        expected$jacquard_version <- report$jacquard_version
        equal(report, expected)
        equal(report, operation(parse(fixture(pair[[2L]]))))
    }
    for (pair in list(c("input", "check_input"), c("output", "check_output"), c("funnel_input", "funnel_input"), c("funnel_output", "funnel_output"))) {
        operation <- getExportedValue("jacquard", paste0("validate_", pair[[1L]]))
        raw <- getExportedValue("jacquard", paste0("validate_", pair[[1L]], "_json"))
        stopifnot(isTRUE(operation(fixture(pair[[2L]]))$valid), !operation("{")$valid)
        stopifnot(identical(operation(fixture(pair[[2L]])), parse(raw(fixture(pair[[2L]])))))
    }
    failure <- tryCatch(check("{"), jacquard_error = identity)
    stopifnot(inherits(failure, "jacquard_error"), identical(failure$code, "invalid_json"))
    request <- parse(fixture("check_input"))
    request$extraction$records[[1L]]$participants$value <- 999L
    stopifnot(check(request)$summary$value_not_in_quote == 1L)

    # JSON input avoids creating a rounded R double before the native call.
    huge <- "10000000000000000000000000000000000000007"
    source <- gsub("Cedar Lab enrolled three volunteers.", paste0("Café enrolled ", huge, " volunteers."), fixture("check_input"), fixed = TRUE)
    source <- sub('"value": 3', paste0('"value": ', huge), source, fixed = TRUE)
    for (iteration in seq_len(30L)) {
        report <- check(source)
        stopifnot(identical(report$claims[[3L]]$literal_counts[[1L]], huge))
        stopifnot(identical(report$claims[[3L]]$status, "supported"))
    }
    for (pair in list(c("check_json", "check_input"), c("audit_sizes_json", "funnel_input"))) {
        operation <- getExportedValue("jacquard", pair[[1L]])
        result <- operation(fixture(pair[[2L]]))
        stopifnot(isTRUE(parse(result)$ok), identical(result, operation(fixture(pair[[2L]]))))
    }
}

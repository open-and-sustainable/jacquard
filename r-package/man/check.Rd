\name{check}
\alias{check}
\alias{audit_sizes}
\alias{check_json}
\alias{audit_sizes_json}
\title{Verify evidence for extracted claims and audit retention by size}
\description{Verify documentary support under explicit rules and compute retention
counts by item size using the Jacquard native library.}
\usage{
check(request)
audit_sizes(request)
check_json(request)
audit_sizes_json(request)
}
\arguments{\item{request}{A request list or UTF-8 JSON string. The \code{_json} functions accept only strings.}}
\value{The parsed functions return a report list. Operational failures signal a
\code{jacquard_error} condition with a \code{code} field. Unsupported claims are
findings in a successful report. The \code{_json} functions return the exact native
JSON envelope containing \code{ok} and either \code{report} or \code{error}.}
\details{Parsed integers beyond the exact range of R doubles are decimal strings.
Use JSON strings for requests containing large integer literals and use the raw
JSON functions to preserve canonical serialization. Calls run locally. The native
library remains loaded for the process lifetime; returned strings are copied and freed.}
\seealso{\code{\link{validate_input}},
\url{https://open-and-sustainable.github.io/jacquard/checker-contract.html}}

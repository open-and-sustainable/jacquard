\name{validate_input}
\alias{validate_input}
\alias{validate_output}
\alias{validate_funnel_input}
\alias{validate_funnel_output}
\alias{validate_input_json}
\alias{validate_output_json}
\alias{validate_funnel_input_json}
\alias{validate_funnel_output_json}
\title{Validate evidence verification and size-audit JSON structures}
\description{Check request and report structures against Jacquard's interface schemas.}
\usage{
validate_input(request)
validate_output(request)
validate_funnel_input(request)
validate_funnel_output(request)
validate_input_json(request)
validate_output_json(request)
validate_funnel_input_json(request)
validate_funnel_output_json(request)
}
\arguments{\item{request}{A list or UTF-8 JSON string. The \code{_json} functions accept only strings.}}
\value{A list with \code{valid} and \code{issues}, or its exact native JSON
representation for the \code{_json} functions. Invalid JSON or structure produces
\code{valid = FALSE}. Native failures signal an error.}
\details{These helpers validate interface structure. Use \code{check} to validate
an extraction against its contract and verify its evidence against the source text.}
\seealso{\code{\link{check}}}

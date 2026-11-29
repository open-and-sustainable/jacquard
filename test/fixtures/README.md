# Synthetic interface examples

All source text, claims, and populations here are invented for Jacquard. The two
output files state the expected findings, source spans, and audit counts. The
checker report includes the actual contract and English-table content hashes.
The software version is `devel`; comparison tests use the running build's version.

Integration tests compare computed reports with these expected outputs and validate
interface shapes and typed round trips. Evidence findings are checked against the
source document, and audit counts against the item population.

The funnel example includes a missing field, an unparsed measurement, zero,
different positive deciles, and repeated linked values. Item `f` contributes once
to each of deciles 1 and 10, despite its repeated value of 1. Every empty cell is
included in the example output.

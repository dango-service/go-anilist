# List and response contracts

[INFERRED] This release publishes the previously vendored list contracts:
`FuzzyDate`, list start/completion dates, manga-capable entry reads,
`GetByIDMalWithType`, `Media.Type`, and format-independent `GetRating` / `SetRating`.
An empty non-nil `FuzzyDate` clears a date; nil omits that mutation field.

[INFERRED] Successful GraphQL responses must contain data. Empty/whitespace
bodies, null envelopes and missing data are errors, rather than empty collections.
Provider errors retain their existing typed error handling. No endpoint changed.

[INFERRED] Tests use local HTTP fixtures, including a valid empty collection.

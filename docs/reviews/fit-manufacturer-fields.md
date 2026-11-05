# FIT manufacturer field handling

The retained full-history failure report identifies the same decoder diagnostic for both rejected inputs: file_id field 1 is declared as a one-byte enum, while the Go SDK's manufacturer profile expects uint16. Its normal fallback pads the field and logs a diagnostic. Move correctly treated that diagnostic as an error; dropping warnings would also hide unrelated malformed fields.

Move now lets the SDK decode only file/device manufacturer metadata using each message definition's declared base type, then restores the profile's scalar uint16 representation before typed message handling. Enum and uint8 invalid markers become uint16 invalid markers; ordinary uint16 values remain unchanged. Arrays and other base types are rejected. No retained bytes, source hashes, sensor values or CRC rules are changed. Other SDK diagnostics remain errors.

This follows the field-size and base-type distinction in the [Garmin FIT protocol](https://developer.garmin.com/fit/protocol/). Bike's Rust adapter uses fitparser and already handles both Enum and UInt16 numeric values. No fresh Bike or Move import of the private files was run for this slice.

Small generated fixtures cover compact file/device metadata, unchanged native activity values, invalid markers, rejected arrays/signed values and CRC rejection. They are authored but unexecuted at the user's request. Full native acceptance of both previously rejected originals remains open; this change addresses the recorded manufacturer diagnostic, not an assertion that every later field in those files is supported.

The review also found a separate context gap: Bike observes creator manufacturer evidence for virtual platforms, whereas Move currently reads native FIT sport/subsport declarations. This is tracked separately so accessory identity cannot silently alter activity eligibility.

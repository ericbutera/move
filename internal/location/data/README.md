# Offline city labels

`cities.csv.gz` contains the unmodified `cities.csv` from [`reverse_geocoder` 4.1.1](https://crates.io/crates/reverse_geocoder/4.1.1), compressed with `gzip -n -9`. Bike uses that same crate and snapshot. The worker builds the same three-dimensional unit-sphere nearest-neighbour index and formats the city with its administrative region, falling back to country code.

The dataset is from [GeoNames](https://www.geonames.org/), available under its [Creative Commons Attribution license](https://www.geonames.org/export/). The upstream crate is MIT OR Apache-2.0; this directory includes its data, with no Rust implementation copied. This is a nearest populated-place label, not an administrative-boundary determination or street address.

Dataset upgrades must be explicit, preserve attribution and update `location.Provenance`. No runtime download or third-party lookup is performed.

Uncompressed source SHA-256: `1de56dc32b0308c6094d5d833441c8ca25827f24e9a6a4cc144223ab5f9b65bf`. Compressed SHA-256: `2a4689ee8ad710110467d1d9011f0bf2c66d8ac27e1212f80dd076fbd4e13628`.

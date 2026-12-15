# MongoDB migration fixtures

The files were generated with the reference Atlas codecs at commit d59f630a, using driver v2.10.1.

- `codecs.bson` contains an ordered document. Both cloud.google.com/go/civil.Date and atlas-core civil.Date hold 2024-02-29 and their respective zero values. Optional and pointer fields use decimal 12.50. Int32 and Int64 both hold 42. Neutral tests explicitly register a cloud-shaped date and compare the entire document to the real cloud-codec output.

`raw-filters.json` lists complete raw filters as hex with expected bsonfilter error names. An empty error name means the exact input bytes must be returned.

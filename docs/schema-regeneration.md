---
title: Schema regeneration
weight: 10
---

The `*_gen.go` files in the repository root hold the generated field types, records and schemas. Never edit them by hand.

They are produced by `tools/generate/main.go` from one input:

- `schema/<dataset-id>.json`: the curated overrides. One file per dataset, listing every RDW field with its English variant name, snake_case property, cast type and optional vocabulary. This is the canonical source of truth. The files are shared with the Rust crate, where the matching `metadata/<dataset-id>.json` snapshots live and where `cargo xtask generate --check` verifies them against RDW's published metadata.

```sh
go run tools/generate/main.go   # regenerate the *_gen.go files
golangci-lint fmt               # format them like the rest of the code
```

CI fails when `scripts/check.sh` finds a formatting or lint difference, and the schema tests fail when a field type and its schema drift apart.

## Adding a dataset

1. Add the `DatasetID` constant, its Socrata id and public name in `datasets.go`.
2. Write `schema/<id>.json` with one entry per RDW field. Every field must be mapped, even if its cast is `excluded`.
3. Run the generator and commit the produced files.
4. Add a typed accessor on `*rdw.Client` in `rdw.go`.
5. Add the dataset to the table in [usage](usage.md).

## Override file format

```json
{
  "dataset_id": "jqs4-4kvw",
  "dataset_variant": "OdometerJudgementExplanations",
  "record": "OdometerJudgementExplanation",
  "fields": [
    {
      "key": "code_toelichting_tellerstandoordeel",
      "variant": "OdometerJudgementCode",
      "property": "odometer_judgement_code",
      "cast": "string"
    }
  ]
}
```

`cast` is one of `string`, `integer`, `decimal`, `boolean`, `calendar_date`, `numeric_date` or `excluded`. A field may carry `"vocabulary": {"exhaustive": true, "values": ["..."]}`.

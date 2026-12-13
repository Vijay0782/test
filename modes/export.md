# Mode: export — Export Tracker to CSV

Export the applications tracker to a CSV file for Excel/Google Sheets.

## Usage

```bash
node export-tracker.mjs                         # print to stdout
node export-tracker.mjs data/reports/tracker.csv  # save to file
```

Recommended: save to `data/reports/tracker.csv` for easy access.

The CSV includes all columns from the tracker: `#`, `Date`, `Company`, `Role`, `Score`, `Status`, `PDF`, `Report`, `Notes`. Rows are sorted newest first.

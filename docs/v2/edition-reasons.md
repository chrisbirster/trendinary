# 04.2 · Explaining a published row

Run the fixture from the repository root with cached Go 1.27.5 modules.

```sh
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -mod=readonly -count=1 -v -run '^TestEditionReasons$' ./internal/scanner
```

The [test](../../internal/scanner/edition_reasons_test.go) invokes the existing
scanner against synthetic RSS signals and fresh in-memory history. Five
timelines of six scans produce 30 fixture cases and 35 chart rows. Each
timeline runs twice from an empty store. The expected evidence comes from
the fixture roster. Assertions check it against the published trend,
the stored scoring snapshot and the signal memberships in its rolling
24-hour window. No extra scoring occurs within a scan.

| Case | Expected evidence and explanation |
| --- | --- |
| Cold start | One signal on one publisher. No comparison. |
| Mirrored story | Two displayed records but one independent item for scoring. |
| Re-entry | Two to four current observations. The first observation adds rolling breadth only. Compare retained attention to the one earlier snapshot, with its value and timestamp. |
| Stale batch | An earlier mirrored batch returns unchanged after 20 minutes. Preserve the earlier poll time and withhold change in the proposed explanation. |
| Tied score | Two distinct rows. The lower slug sorts first when scores match. |
| Publisher burst | Four to eight same-domain repeats enter the filter. Three are retained on one publisher. |

The test-only row separates chart movement, lifecycle and confidence tier.
The score and rank come from the published row. The reason verifies a
qualifying RSS input and the row's place in the finalized order. It does
not claim that third parties independently confirmed a story. Long identical
bodies collapse for scoring. Different IDs without long bodies can still
represent repeats, especially during a publisher burst.

For this corpus the only displayed percentage compares two observed raw
attention values with no engagement. One current scoring signal contributes
eight attention points. The earlier positive value is the denominator.
A gap between publications never becomes an inferred zero or a continuous
audience measurement. The five-minute poll budget is a fixture assumption.

## Important boundary

The existing scanner can still give a stale batch a numeric change against
its earlier snapshot. The fixture expects the existing control to keep its
value and the proposed explanation to withhold it. It does not change Go
responses or connect the preview to the scanner. Source clocks are supplied
by the exercise. Production support for those clocks, a runtime explanation
contract and broader multi-platform validation remain open. A passing test
cannot establish ranking quality, coverage, buyer usefulness or lead time.

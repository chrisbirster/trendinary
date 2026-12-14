# Trendinary v2 · Phase 1 fictional edition

Open [the preview](https://v2.trendinary.com/) or open `v2/index.html` locally. All seven topics, names, dates, channel counts and opportunity estimates belong to a single fictional scenario. No account, external model, scanner, real monitoring or notification service participates. Reload clears the scenario state. Use fictional brand and keyword values only.

## Five-minute walkthrough

1. On Billboard, choose **Blind dates with books** and **Replay history**. Select **The one-colour walk** as a comparison. In 6H move the slider from 09:00 to 08:00 UTC. The library bulletin disappears because its timestamp is 08:34. Play through the last hour. Switch to 30D to inspect a simulated earlier spike.
2. Open **Opportunity** and expand the formula. Check the cost of competing for attention against relevance and evidence confidence. A high score recommends a small test at most. Open the experiment in Studio to make a pitch.
3. Under **For You → Personalize**, name a fictional cafe, choose Food, Home cooks and Tutorial, then exclude books. Espresso ice trays should lead. Return to Billboard to check the original order. Use Reset profile to restore neutral fit.
4. On **Radar**, create a list named Picks, set the keyword to books, select Paper Kite and Blind dates with books, set minimum mentions to 48 and leave growth at 50%. Mark the match Noise, switch to Weekly, then undo the vote. Check that the history retains the match and the digest restores it. Remove the list. The simple Watch button maintains a separate collection below the rules.

## Interpretation and constraints

- Replay ends on June 12, 2026 at 09:00 UTC. The last six hourly samples match the original edition. Ten-minute buckets divide the last hour deterministically. Longer windows use generated earlier hours and rolling daily totals ending at 09:00. The model inserts weekly recurrences. It cannot establish real seasonality or causation. The channel breakdown illustrates a changing mix, without tracking movement by real people. The chart scale uses the whole window. Treat replay as a teaching aid, never a backtest.
- The score averages attention, momentum, inverse competition, inverse saturation, confidence and three shares of relevance. The app shows the inputs. A rounded 70 with confidence at least 70 permits a small test. Otherwise 55 or above means investigate, 40 or above means monitor, and lower values mean pass. Neither thresholds nor confidence values are calibrated. Profile matches are exact, with neutral relevance at 50. Brand labels transfer to new drafts. Reopening a draft preserves edits.
- Alerts combine selected topics, case-insensitive keyword, fictional competitor, rounded positive hourly growth and minimum volume. Up to six lists can match the same observation. Counts include each matching rule. The history shows the latest 20 hits from 24 or 168 hours. Noise removes that hit from digest counts. Useful records feedback without changing scoring. Digest recommendations deduplicate topics and respect exclusions. Alert history and global NOW keep excluded topics visible.
- Partial, stale and quiet editions suppress results. No live evidence, automation credential, live rollback or paid service is required to explore the four features.

## Verification

From tests/v2 run `npm test` for the dependency-free suite. Follow [the browser setup](../tests/v2/README.md) and run `V2_GATE=1 npm run all` for coverage, accessibility, visual and journey checks. The first Phase 1 UI commit is the new visual reference for intentional changes to navigation, topic controls and the three new screens. Comparisons to that reference protect subsequent changes. They cannot independently validate the original design.

Deployment is a manual upload of the three staged static files to the existing v2 Pages project. Its live slot is separate from the v1 application. No private inputs or project documentation belong in the upload.

# Winding Way

[Discover learning resources](https://windingway.mistystep.io/) from birth through college. Search by name, skill or place, browse overlapping collections and compare costs, prerequisites and ways to get started. Edit the collection order in `collections.go` and the resource descriptions in `data/resources.json`.

Explore [learning paths](https://windingway.mistystep.io/paths/), [nearby programs](https://windingway.mistystep.io/nearby/) and [state references](https://windingway.mistystep.io/states/). Parents can compare, print and share saved activities and resources. Bookmarks and theme settings stay in the browser. Shared links use public item IDs in a URL fragment. `#list=` opens a list and `#pair=` opens a comparison. Neither changes the recipient’s bookmarks until they choose to save. Search text stays on the device.

## Run locally

Use Go 1.25 or later from the repository root. The generator embeds the templates, illustration, styles and JavaScript. The finished site needs only a static host.

```sh
go test ./...
go vet ./...
go run . validate
go run . build
python3 -m http.server 8327 --bind 127.0.0.1 --directory dist
```

To test extensionless URLs like `/privacy` and `/terms` with production routing and headers, use `npx wrangler@4.173.1 dev --local` instead of the Python server.

Open [the local guide](http://127.0.0.1:8327/). Rebuild after edits. A failed validation leaves the previous output intact.

## Query the guide

Query commands write JSON. Place filters before the search text. Use `--data DIR` before a command to read another catalog.

```sh
go run . search --age 0
go run . search --stage elementary --subject Math --access Free
go run . search phonics
go run . show mentava
go run . next make-a-square
go run . near yuba-city
go run . compare mentava ufli
go run . review
go run . review --against /path/to/approved/guide.json
go run . review --check-links
```

Age suggests a starting stage. Use `--stage` to choose one directly. The website uses the same records as the CLI. Download the [guide](https://windingway.mistystep.io/guide.json) or the [original research](https://windingway.mistystep.io/dump.json) as JSON.

## Edit and review

- Keep [the product intent](intent/learning.md), [reference commitments](intent/continuity.md) and [visual design](intent/design/DESIGN.md) current when changing the experience.
- In `data/resources.json`, record the primary source, who it suits, something a parent can try, a specific caveat and the date the source was read. Confirm terms, access, location and eligibility before changing that date.
- In `data/steps.json`, pair a recognizable observation with an activity, variations, source ID and follow-up resource or path. In `data/paths.json`, list resource IDs in reading order. Keep published IDs stable for bookmarks.
- The one-page handout in `web/six-activities.pdf` links to six activities and the local guides. If these routes change, check the PDF links and scan its printed QR code before publishing.
- The [source review workflow](.github/workflows/source-review.yml) runs Mondays at 13:17 UTC and on manual dispatch. Its summary lists redirects, failed checks, skipped requests and overdue sources. Local listings and resources with potential costs come up for review after 30 days. Other free resources come up after 180 days. Inspect flagged pages in a browser. A server may block automated checks. The job never updates a fact or publishes a change.
- The original entries, state records and sources live in `data/{entries,states,sources}/*.yaml`. These are a separate, dated archive outside the provider review job. Preserve the conditions on every duty and each dated statute or agency quotation. The current guide links back to the original entry research.

## Publish

Before publishing, run `go run . review --against /path/to/approved/guide.json` with the last approved export stored outside the build directory. Check `compared` is true. Recheck new resources, the provider details listed in `changed_fields` and any sources marked `due`. Comparison is offline and read-only. It detects edits in the catalog. Only a visit to the provider can confirm current terms.

After verifying locally, build from a clean commit. Production uses the existing `project-mercury` Cloudflare Worker and monitoring identifiers so both public addresses stay available. The optional `POSTHOG_KEY` is a public project token supplied at build time. Leave it unset for local use. Production builds enable error reporting. Use an authenticated Wrangler installation.

```sh
MERCURY_ENVIRONMENT=production go run . build
npx wrangler@4.173.1 deploy --dry-run
npx wrangler@4.173.1 deployments list
npx wrangler@4.173.1 deploy --keep-vars
```

Record the previous version ID before deployment. Verify `/version.json`, `/api/health` and `/healthz` against `git rev-parse HEAD` on windingway.mistystep.io and projectmercury.mistystep.io. If a release breaks the guide, restore the previous Worker version with `npx wrangler@4.173.1 rollback VERSION_ID` and verify both addresses again.

On desktop and a narrow phone, open an activity, save it and its source, reload, compare them and open a copied link in another browser. Confirm an existing list survives. Try a library search, clear an empty result, switch from Sacramento to Yuba City, follow a college path and expand a California citation. Check a missing URL returns the guide’s 404 page.

## Release checks

[Domain promises](intent/) use permanent `filename/number` IDs. The [visual contract](intent/design/DESIGN.md) can change independently. [Visitor walks](automations/simulacra/) map those IDs to scheduled visits. Keep the visitor brief separate from observer checks. The [pack selection](automations/packs.toml) inherits the studio baseline. Local orders check [guide continuity](automations/guide-continuity.toml) and [review flagged providers](automations/source-triage.toml).

The build keeps the original asset URLs and serves content-addressed copies from `/assets/`. The digest of a stylesheet includes its font URLs. HTML and the public catalog URLs remain revalidatable. The primary navigation uses the browser Navigation API where available. Static links still work independently.

To repeat the Chrome checks, build with `MERCURY_ENVIRONMENT=production go run . build` without analytics and serve with `npx wrangler@4.173.1 dev --local --port 8327`. In another terminal run the following with Chrome and Node 24 installed.

```sh
tools=$(mktemp -d)
npm install --prefix "$tools" playwright-core@1.66.1
NODE_PATH="$tools/node_modules" node scripts/check-guide.cjs "$tools/captures"
```

Check the exact revision on its deployed HTTPS preview. From the pinned Supercortex checkout, run `node scripts/live-feel-probe.mjs "$PREVIEW_URL" --selector '#free'` and repeat for `[data-save="mentava"]`, `.top nav a[href="/"]` and `.top nav a[href="/saved/"]`. On `/nearby/` use `[data-region]:nth-child(2)`. Keep cold and warm timings, the waterfall, immutable headers, conditional responses and five-second interaction traces with that revision.

# Changelog

All notable changes to the mphotos backend are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html)
(pre-1.0: a minor bump carries features and breaking changes, a patch bump carries
fixes). Entries call out **Frontend impact** whenever a change needs matching work
in the `mphotos-svelte` / `mphotos-ui` frontends.

## [Unreleased]

### Added

- Small versions of the portrait, landscape and natural-size images, with the same
  proportions and centre crop as the large ones and no EXIF (like `thumbs`):
  `GET /api/portraits-small/{id}.jpg` (480×600), `/api/landscapes-small/{id}.jpg`
  (640×335) and `/api/resizes-small/{id}.jpg` (640 wide). They are made at import
  and on crop/rotate, and removed with the photo. A missing one returns 404, like
  every image route. **Deploy:** run `mphotos photo generate` once after upgrading
  to make them for existing photos and videos. **Frontend impact:** new optional
  routes; use them only after the backend is deployed and `photo generate` has run.

### Changed

- `photo generate` no longer skips videos completely: it makes any missing small
  versions from their large ones (their poster frame isn't kept, so the rest can't
  be remade). Photos are still remade in full from the original.

- The server refuses to start when `auth.password` (with `auth.method: password`),
  `session.authKey` or `session.encKey` is empty, and password login never accepts an
  empty configured password. Before, an empty `auth.password` let an empty login in as
  owner. **Deploy:** check those are set (in `config.yaml` or the env) before upgrading.
  **Frontend impact:** none.

### Fixed

- `MPHOTOS_*` environment variables now override `config.yaml` for the server and
  all CLI commands (`MPHOTOS_DB_PASSWORD`, `MPHOTOS_AUTH_PASSWORD`,
  `MPHOTOS_GOOGLE_CLIENTSECRET`, `MPHOTOS_SESSION_AUTHKEY`, `MPHOTOS_SESSION_ENCKEY`, …:
  the key upper-cased with `.` as `_`). Before, only the tests honoured them. An unset
  or empty variable falls back to the file, so existing configs keep working and
  secrets can move to a systemd `EnvironmentFile=`. **Frontend impact:** none.

- Ended import jobs are now removed from memory 10 minutes after they finish; before,
  every Drive sync and local video upload stayed in the job table until a restart.
  **Frontend impact:** none (well past the last poll).
- Cancelling a job that is still queued (e.g. behind a long video transcode) marks it
  `CANCELLED` immediately and removes its staged upload, instead of reading
  `SCHEDULED` until the worker reaches it. **Frontend impact:** none — the "Stopping…"
  state just ends at the next poll.

### Removed

- The deprecated `GET /api/drive/job/{jobid}` alias; use `GET /api/jobs/{jobid}`.
  **Frontend impact:** deploy together with or after mphotos-svelte PR #30, which
  switches polling to `/api/jobs`.

## [0.8.0] - 2026-10-06

### Added

- Job endpoints under `/api/jobs`, since import jobs aren't Drive-specific (local
  video uploads create them too):
  - `GET /api/jobs/{jobid}`: job status (same response as before).
  - `PUT/POST /api/jobs/{jobid}/cancel` (owner): stops a queued or running import job —
    Drive image sync, Drive video sync, or a local video upload. Image jobs stop
    before the next file; video jobs also interrupt the current download/transcode.
    Files imported before the cancel are kept. The job ends in a new state,
    `CANCELLED` (distinct from `ABORTED`, which means it failed). The call returns
    the job snapshot, which may still read `SCHEDULED`/`STARTED` until the worker
    stops; cancelling a job that already ended is a no-op.

  **Frontend impact:** poll `GET /api/jobs/{jobid}` instead of
  `/api/drive/job/{jobid}`, add a cancel action on running jobs, and handle
  `CANCELLED` in the job poller. Starting jobs is unchanged
  (`/api/drive/job/schedule`, `/api/drive/video/job/schedule`, `/api/local/upload`).

- `PUT/POST /api/local/check` (owner): takes `{"md5s": [...]}` and returns
  `{"md5s": {"<md5>": true|false, ...}}` — whether each is already imported. This lets a client hash local
  files (e.g. a picked directory) and upload only the new ones, like the Drive check.
  Previously the route was an unimplemented stub that always returned a 500.
  **Frontend impact:** optional — needs client-side MD5 (WebCrypto has no MD5;
  use e.g. `hash-wasm`, hashing the raw file bytes).

### Changed

- `GET /api/drive/job/{jobid}` is **deprecated** in favour of `GET /api/jobs/{jobid}`.
  It still works for now and will be removed once the frontend has switched.

- **Schema v11:** camera `focusRange` / `macroFocusRange` (cm) are now decimal
  (`REAL`) instead of integer, so values like a 1.5 cm macro distance can be stored.
  Previously a decimal sent by the frontend was rejected. Run `db upgrade` on deploy;
  existing values convert without loss. **Frontend impact:** none — the svelte
  dialog already sends these as decimals.

## [0.7.0] - 2026-09-30

### Added

- Video support. Videos import from the same Google Drive folder via a separate
  video sync (`PUT /api/drive/video/job/schedule`) and from local upload, are
  transcoded server-side to H.264 MP4 (mimage v0.2.0 / ffmpeg), and become
  first-class media rows (`kind="video"`, `duration`) alongside photos — played
  from `/api/images/<id>.mp4` (range requests) with a poster-derived thumbnail.
  `GET /api/capabilities` reports whether video is available (`{videoEnabled}`,
  Drive-independent), and `GET /api/drive/check` now reports counts by kind (`{images, videos}`);
  failed imports (HDR, truncated, …) are recorded in an `import_error` table and
  skipped on later syncs, and job status now carries per-file `added/skipped/failed`
  with failure reasons. Requires `ffmpeg`/`ffprobe` on the server; without them
  video is disabled and photos are unaffected.
  - **Frontend impact:** switch on `kind` to render a `<video>` (poster from
    `/api/squares/<id>.jpg`, source `/api/images/<id>.mp4`). Build variant/thumbnail
    URLs from `<id>.jpg` but play/download from `FileName` — they differ for video.
    Local video upload returns a **job** (async) to poll, not a photo. `GET /api/drive/check`
    changed shape from a file list to counts by kind.

### Fixed

- `GET /api/cameras` no longer fails (500 in the envelope) when a camera row has
  NULL columns. Every camera column is now non-null with a default, and a v9
  migration backfills existing NULLs. Previously a single NULL (e.g. `year`)
  aborted the row scan and took out the whole list.

## [0.6.1] - 2026-08-20

### Added

- `db check` CLI subcommand — a read-only gate that exits non-zero (with a
  message) when the database schema doesn't match the binary. Intended for a
  deploy script to run before starting the server, which otherwise hard-stops
  and crash-loops on a mismatch while `systemctl start` reports success.

### Fixed

- `db upgrade` now exits non-zero when a migration fails (it previously printed
  the error but exited 0, hiding failures from deploy scripts).

## [0.6.0] - 2026-08-19

### Added

- Guest deletion. `DELETE /api/guests/{guestid}` lets the owner delete any guest,
  and `DELETE /api/guest` lets a logged-in guest delete their own account (which
  also clears their session). Both remove all of the guest's data — likes,
  comments, one-time codes, and avatar files.
  - **Frontend impact:** the owner guest list can offer a delete action, and the
    guest account page can offer "delete my account".

## [0.5.1] - 2026-08-19

### Changed

- The server now verifies the database schema version at startup and refuses to
  start — with a clear message — when the database is behind or ahead of the
  binary, instead of failing later at runtime on a missing column. Upgrading
  remains a deliberate, separate `db upgrade` step (the server never auto-migrates).

## [0.5.0] - 2026-08-07

### Added

- `GET /api/guest` (plus the guest login/verify and avatar-mutation responses) now
  includes the guest's own id as `guestId`, so a logged-in guest can build their own
  avatar URL `/api/guest/avatar/{guestId}` — the same field name reactions and comments
  already use.
  - **Frontend impact:** the guest profile page and edit dialog can now show and manage
    the guest's *own* avatar (others' already worked via `guestId` in likes/comments).
- Photo responses now include `sourceOther`, the original image format (`tiff`, `png`, …),
  omitted when empty (photos imported before conversion tracking).
  - **Frontend impact:** optional — enables a "converted from TIFF/PNG/…" badge.

## [0.4.0] - 2026-08-07

### Added

- Multi-format photo import: accept JPEG, TIFF, PNG, GIF and BMP on both Drive and
  local upload. Non-JPEG sources are converted to JPEG, preserving embedded
  EXIF/XMP/IPTC where present (e.g. TIFF). The format is detected by content, not
  by the reported mime type or file extension.
  - **Frontend impact:** upload UIs can offer the new formats; worth messaging that
    non-JPEG originals are stored as JPEG.
- "No Camera" handling: photos with no camera EXIF (PNG/GIF/BMP, or a stripped
  JPEG) resolve to a single "No Camera" camera instead of a blank camera row, and
  are filterable like any other camera. A v7→v8 database migration backfills
  existing blank-camera data.

### Changed

- **Guest avatar URL** moved from `/api/guest/{guestid}/avatar[/{size}]` to
  `/api/guest/avatar/{guestid}[/{size}]`.
  - **Frontend impact:** update the avatar image `src` to the new path. Not yet
    consumed by either frontend, so no live breakage.
- `photo.sourceOther` now records the original image format (`jpeg`, `tiff`, …);
  previously it was unused.

### Fixed

- Server no longer panics at startup from a route-pattern conflict between the
  guest avatar and guest likes routes.

## [0.3.0] - 2026-08-07

Baseline release — changelog tracking starts here. This summarizes the major work
merged since v0.2.0 (2021); see the git history for the full detail.

### Added

- Guest accounts redesign: email one-time-code login, expiring signup,
  configurable session lifetime, and richer guest profiles with avatars.
- Server-side photo filtering on `/api/photos` and a public photostream.
- Multi-step, forward-only database migration framework.

### Fixed

- Guest email addresses are no longer leaked from the likes endpoint.
- Several camera handler defects and a swallowed DAO error.

[Unreleased]: https://github.com/msvens/mphotos/compare/v0.8.0...HEAD
[0.8.0]: https://github.com/msvens/mphotos/releases/tag/v0.8.0
[0.7.0]: https://github.com/msvens/mphotos/releases/tag/v0.7.0
[0.6.1]: https://github.com/msvens/mphotos/releases/tag/v0.6.1
[0.6.0]: https://github.com/msvens/mphotos/releases/tag/v0.6.0
[0.5.1]: https://github.com/msvens/mphotos/releases/tag/v0.5.1
[0.5.0]: https://github.com/msvens/mphotos/releases/tag/v0.5.0
[0.4.0]: https://github.com/msvens/mphotos/releases/tag/v0.4.0
[0.3.0]: https://github.com/msvens/mphotos/releases/tag/v0.3.0

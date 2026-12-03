#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

rm -rf fsexample
mkdir -p fsexample/src fsexample/dest/foo

mkdir -p fsexample/src/bar
printf 'AFULEPA\n' > fsexample/src/bar/afulepa
touch fsexample/src/bar/tosave

mkdir -p fsexample/src/fooobarr/nested
printf 'AFULEPA\n' > fsexample/src/fooobarr/afulepa
printf 'NESTED\n' > fsexample/src/fooobarr/nested/deep.txt
touch fsexample/src/fooobarr/saved

mkdir -p fsexample/src/docs
printf 'fscopy manual\n' > fsexample/src/docs/readme.txt
dd if=/dev/urandom of=fsexample/src/docs/manual.pdf bs=1M count=3 status=none
touch fsexample/src/docs/tosave

mkdir -p fsexample/src/media
dd if=/dev/urandom of=fsexample/src/media/video.mp4 bs=1M count=5 status=none
dd if=/dev/urandom of=fsexample/src/media/song.flac bs=1K count=512 status=none
touch fsexample/src/media/saved

mkdir -p fsexample/src/backups/2026-12-01
dd if=/dev/urandom of=fsexample/src/backups/2026-12-01/dump.tar bs=1M count=2 status=none
printf 'INSERT 1;\n' > fsexample/src/backups/2026-12-01/db.sql

mkdir -p 'fsexample/src/some.folder.with.a.really.long.release-style.name.that.stretches.across.the.source.panel.2026.1080p.WEB-DL.DDP5.1.H.264'
printf 'BIG NAME\n' > 'fsexample/src/some.folder.with.a.really.long.release-style.name.that.stretches.across.the.source.panel.2026.1080p.WEB-DL.DDP5.1.H.264/file'

mkdir -p 'fsexample/src/an-even-longer-name-to-check-row-truncation-and-overlap-when-the-destination-column-squeezes-the-grid-on-medium-screens-really-long-release-style-name'
printf 'BIG NAME\n' > 'fsexample/src/an-even-longer-name-to-check-row-truncation-and-overlap-when-the-destination-column-squeezes-the-grid-on-medium-screens-really-long-release-style-name/file'
touch 'fsexample/src/an-even-longer-name-to-check-row-truncation-and-overlap-when-the-destination-column-squeezes-the-grid-on-medium-screens-really-long-release-style-name/tosave'

printf '*\n' > fsexample/.gitignore

echo "fsexample recreated:"
find fsexample -mindepth 1 -not -name '.gitignore' | sort | sed 's/^/  /'

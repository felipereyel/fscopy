#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

rm -rf fsexample
mkdir -p fsexample/src fsexample/dest/foo

# --- simple names -----------------------------------------------------------
mkdir -p fsexample/src/bar
printf 'AFULEPA\n' > fsexample/src/bar/afulepa
touch fsexample/src/bar/tosave

mkdir -p fsexample/src/fooobarr/nested
printf 'AFULEPA\n' > fsexample/src/fooobarr/afulepa
printf 'NESTED\n' > fsexample/src/fooobarr/nested/deep.txt
touch fsexample/src/fooobarr/saved

# --- name variations --------------------------------------------------------
mkdir -p 'fsexample/src/folder with spaces'
printf 'SPACED\n' > 'fsexample/src/folder with spaces/some file.txt'
touch 'fsexample/src/folder with spaces/tosave'

mkdir -p 'fsexample/src/double  inner  spaces'
printf 'DOUBLE\n' > 'fsexample/src/double  inner  spaces/file'

mkdir -p 'fsexample/src/CamelCase Folder'
printf 'CAMEL\n' > 'fsexample/src/CamelCase Folder/File Name.txt'
touch 'fsexample/src/CamelCase Folder/saved'

mkdir -p 'fsexample/src/UPPER_SNAKE_CASE'
printf 'UPPER\n' > 'fsexample/src/UPPER_SNAKE_CASE/file'

mkdir -p 'fsexample/src/kebab-case-and_underscore_mix'
printf 'MIX\n' > 'fsexample/src/kebab-case-and_underscore_mix/file'

mkdir -p "fsexample/src/it's got an apostrophe"
printf 'QUOTE\n' > "fsexample/src/it's got an apostrophe/file"

mkdir -p 'fsexample/src/[bracketed] (and) parenthesized + plus & amp %25'
printf 'SPECIAL\n' > 'fsexample/src/[bracketed] (and) parenthesized + plus & amp %25/file'

mkdir -p 'fsexample/src/café & naïve'
printf 'UNICODE\n' > 'fsexample/src/café & naïve/ünïcode file.txt'
touch 'fsexample/src/café & naïve/saved'

mkdir -p 'fsexample/src/日本語フォルダ'
printf 'CJK\n' > 'fsexample/src/日本語フォルダ/file'

mkdir -p 'fsexample/src/name.ends.with.dot.'
printf 'DOTEND\n' > 'fsexample/src/name.ends.with.dot./file'

mkdir -p 'fsexample/src/.hidden-dot-folder'
printf 'HIDDEN\n' > 'fsexample/src/.hidden-dot-folder/file'

# --- long release-style names ----------------------------------------------
mkdir -p 'fsexample/src/some.folder.with.a.really.long.release-style.name.that.stretches.across.the.source.panel.2026.1080p.WEB-DL.DDP5.1.H.264'
printf 'BIG NAME\n' > 'fsexample/src/some.folder.with.a.really.long.release-style.name.that.stretches.across.the.source.panel.2026.1080p.WEB-DL.DDP5.1.H.264/file'

mkdir -p 'fsexample/src/an-even-longer-name-to-check-row-truncation-and-overlap-when-the-destination-column-squeezes-the-grid-on-medium-screens-really-long-release-style-name'
printf 'BIG NAME\n' > 'fsexample/src/an-even-longer-name-to-check-row-truncation-and-overlap-when-the-destination-column-squeezes-the-grid-on-medium-screens-really-long-release-style-name/file'
touch 'fsexample/src/an-even-longer-name-to-check-row-truncation-and-overlap-when-the-destination-column-squeezes-the-grid-on-medium-screens-really-long-release-style-name/tosave'

# --- deep nesting -----------------------------------------------------------
mkdir -p 'fsexample/src/deep folder/a/b/c/d/e'
printf 'DEEP\n' > 'fsexample/src/deep folder/a/b/c/d/e/leaf file.txt'

# --- second pair (mini): light content for tab tests ------------------------
mkdir -p fsexample/mini_src/media fsexample/mini_dest/media
printf 'MINI\n' > fsexample/mini_src/media/file

mkdir -p fsexample/mini_src/notes
printf 'NOTES\n' > fsexample/mini_src/notes/todo.txt
touch fsexample/mini_src/notes/tosave

# --- small payload for progress bar testing ---------------------------------
mkdir -p fsexample/src/media
dd if=/dev/urandom of=fsexample/src/media/payload.bin bs=256K count=1 status=none
dd if=/dev/urandom of=fsexample/src/media/payload2.bin bs=64K count=1 status=none
touch fsexample/src/media/saved

printf '*\n' > fsexample/.gitignore

echo "fsexample recreated:"
find fsexample -mindepth 1 -not -name '.gitignore' | sort | sed 's/^/  /'

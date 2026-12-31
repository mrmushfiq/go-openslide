#!/usr/bin/env bash
# Builds testdata/checker.tiff: a synthetic generic tiled TIFF whose level 0
# is a 1px black/white checkerboard (2048x1536) with levels at downsample
# 1, 4 and 16, like Aperio SVS. Lossless, so tests can check exact averages.
# Requires libvips (vips) and libtiff tools (tiffcp, tiffset).
set -euo pipefail
out="${1:-testdata/checker.tiff}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

vips xyz "$tmp/xy.v" 2048 1536
vips extract_band "$tmp/xy.v" "$tmp/x.v" 0
vips extract_band "$tmp/xy.v" "$tmp/y.v" 1
vips add "$tmp/x.v" "$tmp/y.v" "$tmp/s.v"
vips boolean_const "$tmp/s.v" "$tmp/b.v" and 1
vips linear "$tmp/b.v" "$tmp/g.v" 255 0 --uchar
vips bandjoin "$tmp/g.v $tmp/g.v $tmp/g.v" "$tmp/l0.v"
vips colourspace "$tmp/l0.v" "$tmp/l0s.v" srgb
vips shrink "$tmp/l0s.v" "$tmp/l1.v" 4 4
vips shrink "$tmp/l0s.v" "$tmp/l2.v" 16 16

for l in l0s l1 l2; do
  vips tiffsave "$tmp/$l.v" "$tmp/$l.tif" --tile --tile-width 256 --tile-height 256 --compression deflate
done
mkdir -p "$(dirname "$out")"
tiffcp -t -w 256 -l 256 -c zip "$tmp/l0s.tif" "$tmp/l1.tif" "$tmp/l2.tif" "$out"
# OpenSlide only treats directories marked as reduced-resolution as levels.
for d in 1 2; do tiffset -d "$d" -s 254 1 "$out"; done
echo "wrote $out"

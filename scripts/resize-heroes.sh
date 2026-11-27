#!/usr/bin/env bash
# Regenerates the 480w/768w hero variants. Requires ffmpeg with libwebp.
set -euo pipefail

cd "$(dirname "$0")/.."

for src in \
  public/cirugia/cirugia-oral.webp \
  public/endodoncia/IMG_2071.webp \
  public/implantologia-peridoncia/IMG_1873.webp \
  public/medicina-estetica/IMG_2003.webp \
  public/ortodoncia/ortodoncia.webp \
  public/rehabilitacion-oral/IMG_1963-r.webp; do
  base="${src%.webp}"
  for w in 480 768; do
    ffmpeg -y -v error -i "$src" -vf "scale=${w}:-2" -c:v libwebp -quality 75 -compression_level 6 "${base}-${w}.webp"
  done
done

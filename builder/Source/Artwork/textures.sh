#!/usr/bin/env bash
# Compile game textures from the supplied source art and the extracted emblem.
# Run from Source after go run Artwork/pack.go.
set -eu
font="${TITLE_FONT:-/usr/share/fonts/truetype/artifacts/cormorant-garamond/CormorantGaramond_700Bold.ttf}"
raw=(-define dds:mipmaps=0 -define dds:compression=none)
magick Artwork/Insignia.dds -resize 412x138 -background none -gravity northwest -extent 630x200-208-12 -type TrueColorAlpha "${raw[@]}" Artwork/C5U_Menu.dds
magick -size 1920x1200 xc:none \
  \( Artwork/Insignia.dds -resize 664x222 \) -gravity north -geometry +0+226 -compose over -composite \
  -font "$font" -gravity center -kerning 7 -pointsize 26 \
  -fill '#090b0b' -stroke '#110a04d0' -strokewidth 4 -annotate +0+332 'LOADING' \
  -fill '#ffe1a0' -stroke none -annotate +0+330 'LOADING' \
  -stroke '#f4cc85' -strokewidth 1 -draw 'line 775,930 855,930 line 1065,930 1145,930' \
  -type TrueColorAlpha "${raw[@]}" Artwork/Title.dds
# Preserve the supplied scenery for logo-only builds. Set REBUILD_SCENE=1 after changing Harbour.png.
if [[ ! -f Artwork/Harbour.dds || ${REBUILD_SCENE:-0} == 1 ]]; then
magick Artwork/Harbour.png -resize '1672x940!' -define dds:mipmaps=0 -define dds:compression=dxt1 -define dds:cluster-fit=true Artwork/Harbour.dds
fi

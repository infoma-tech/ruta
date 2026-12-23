# The environment the visual goldens are drawn in: `make visual-test` and
# `make visual-update` run inside it. A change here can move pixels, so follow
# it with `make visual-update` and look at the images.
FROM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50

ARG SNAPSHOT=20261222T000000Z
ARG CHROMIUM=156.0.8078.159-1~deb13u1

# Packages come from a dated Debian snapshot, the same for amd64 and arm64.
RUN rm /etc/apt/sources.list.d/debian.sources \
 && for suite in "debian trixie" "debian-security trixie-security"; do \
      set -- $suite; \
      printf 'deb [check-valid-until=no signed-by=/usr/share/keyrings/debian-archive-keyring.pgp] http://snapshot.debian.org/archive/%s/%s %s main\n' "$1" "$SNAPSHOT" "$2" >>/etc/apt/sources.list; \
    done \
 && apt-get -o Acquire::Retries=5 update \
 && apt-get -o Acquire::Retries=5 install -y --no-install-recommends \
      chromium="$CHROMIUM" chromium-common="$CHROMIUM" \
      fontconfig \
      fonts-roboto-unhinted='2:0~20170802-4' \
      fonts-dejavu-mono='2.37-8' \
      fonts-noto-color-emoji='2.051-0+deb13u1' \
 && rm -rf /var/lib/apt/lists/*

# Every generic family the stylesheets can reach resolves to one of the fonts
# above, drawn with grayscale antialiasing and no hinting.
RUN printf '%s\n' \
      '<?xml version="1.0"?>' \
      '<!DOCTYPE fontconfig SYSTEM "urn:fontconfig:fonts.dtd">' \
      '<fontconfig>' \
      '  <match target="font">' \
      '    <edit name="antialias" mode="assign"><bool>true</bool></edit>' \
      '    <edit name="hinting" mode="assign"><bool>false</bool></edit>' \
      '    <edit name="rgba" mode="assign"><const>none</const></edit>' \
      '  </match>' \
      '  <alias binding="strong"><family>sans-serif</family><prefer><family>Roboto</family><family>Noto Color Emoji</family></prefer></alias>' \
      '  <alias binding="strong"><family>serif</family><prefer><family>Roboto</family><family>Noto Color Emoji</family></prefer></alias>' \
      '  <alias binding="strong"><family>system-ui</family><prefer><family>Roboto</family><family>Noto Color Emoji</family></prefer></alias>' \
      '  <alias binding="strong"><family>monospace</family><prefer><family>DejaVu Sans Mono</family><family>Noto Color Emoji</family></prefer></alias>' \
      '</fontconfig>' \
      >/etc/fonts/local.conf \
 && fc-cache -f

# Writable by whichever user runs the container; a new cache volume copies the
# mode.
RUN mkdir -p /cache && chmod 1777 /cache
ENV HOME=/tmp \
    GOCACHE=/cache/build \
    GOMODCACHE=/cache/mod \
    GOFLAGS=-buildvcs=false \
    GOTOOLCHAIN=local \
    LANG=C.UTF-8 \
    TZ=UTC \
    RUTA_VISUAL=1
WORKDIR /src/tools/browsertest

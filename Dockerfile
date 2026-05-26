# ═══════════════════════════════════════════════════════════════════════════
# STAGE 1 — Compile Go binary
# ═══════════════════════════════════════════════════════════════════════════
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates
WORKDIR /src

# Cache deps
COPY go.mod ./ 
# We remove go.sum from COPY and RUN go mod tidy to generate it on the fly
RUN go mod tidy && go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /quotlylite .

# ═══════════════════════════════════════════════════════════════════════════
# STAGE 2 — Minimal runtime: Debian Bookworm + Chromium + fonts
# ═══════════════════════════════════════════════════════════════════════════
FROM debian:bookworm-slim

# ── System deps + Chromium ────────────────────────────────────────────────
RUN apt-get update && apt-get install -y \
    ca-certificates tzdata curl wget unzip fontconfig \
    libnss3 libatk1.0-0 libatk-bridge2.0-0 libcups2 libdrm2 \
    libxcomposite1 libxdamage1 libxext6 libxfixes3 libxrandr2 \
    libgbm1 libasound2 libxshmfence1 libxkbcommon0 libpango-1.0-0 libcairo2 \
    chromium git --no-install-recommends && \
    rm -rf /var/lib/apt/lists/*

# ── ALL FONT PACKAGES (Debian Bookworm compatible names) ───────────────────
RUN apt-get update && apt-get install -y \
    fonts-noto fonts-noto-core fonts-noto-extra fonts-noto-ui-core fonts-noto-ui-extra \
    fonts-noto-cjk fonts-noto-cjk-extra fonts-noto-color-emoji fonts-noto-mono \
    fonts-dejavu fonts-dejavu-core fonts-dejavu-extra \
    fonts-liberation fonts-liberation2 \
    fonts-freefont-ttf fonts-freefont-otf \
    fonts-symbola fonts-ancient-scripts fonts-unifont \
    fonts-arabeyes fonts-hosny-amiri fonts-kacst fonts-kacst-one \
    fonts-sil-scheherazade fonts-sil-lateef fonts-hosny-thabit fonts-farsiweb fonts-nafees \
    fonts-deva fonts-beng fonts-gujr fonts-knda fonts-mlym fonts-orya fonts-guru fonts-taml fonts-telu \
    fonts-lklug-sinhala fonts-lohit-deva fonts-lohit-beng-assamese fonts-lohit-beng-bengali \
    fonts-lohit-gujr fonts-lohit-knda fonts-lohit-mlym fonts-lohit-orya fonts-lohit-guru \
    fonts-lohit-taml fonts-lohit-taml-classical fonts-lohit-telu \
    fonts-pagul fonts-samyak-deva fonts-samyak-gujr fonts-samyak-mlym fonts-samyak-taml \
    fonts-sarai fonts-smc fonts-yrsa-rasa \
    fonts-tibetan-machine fonts-tlwg-garuda fonts-tlwg-kinnari fonts-tlwg-laksaman \
    fonts-tlwg-loma fonts-tlwg-mono fonts-tlwg-norasi fonts-tlwg-purisa fonts-tlwg-sawasdee \
    fonts-tlwg-typewriter fonts-tlwg-typist fonts-tlwg-typo fonts-tlwg-umpush fonts-tlwg-waree \
    fonts-khmeros fonts-lao fonts-sil-padauk fonts-sil-mondulkiri fonts-sil-charis \
    fonts-sil-gentium fonts-sil-gentium-basic fonts-sil-abyssinica fonts-sil-ezra \
    fonts-sil-andika fonts-sil-doulos \
    fonts-arphic-ukai fonts-arphic-uming fonts-vlgothic fonts-takao fonts-takao-gothic \
    fonts-takao-mincho fonts-ipafont fonts-ipafont-gothic fonts-ipafont-mincho \
    fonts-ipaexfont fonts-ipaexfont-gothic fonts-ipaexfont-mincho \
    fonts-unfonts-core fonts-unfonts-extra fonts-nanum fonts-nanum-coding fonts-nanum-extra \
    fonts-baekmuk fonts-wqy-microhei fonts-wqy-zenhei \
    culmus culmus-fancy fonts-bpg-georgian \
    fonts-droid-fallback fonts-roboto fonts-cantarell fonts-open-sans \
    fonts-firacode fonts-jetbrains-mono fonts-inconsolata fonts-mononoki \
    fonts-mathjax fonts-stix fonts-lyx fonts-texgyre \
    --no-install-recommends && rm -rf /var/lib/apt/lists/* || true

# ── Download complete Noto stack from Google Fonts ─────────────────────────
RUN mkdir -p /usr/share/fonts/truetype/noto-manual
ENV NB="https://github.com/googlefonts/noto-fonts/raw/main/hinted/ttf"
RUN for f in \
    "NotoSansSymbols/NotoSansSymbols-Regular.ttf" \
    "NotoSansSymbols/NotoSansSymbols-Bold.ttf" \
    "NotoSansSymbols2/NotoSansSymbols2-Regular.ttf" \
    "NotoSansMath/NotoSansMath-Regular.ttf" \
    "NotoMusic/NotoMusic-Regular.ttf" ; do \
    wget -q -O "/usr/share/fonts/truetype/noto-manual/$(basename $f)" "${NB}/${f}" || true ; done
RUN for s in Adlam Ahom AnatolianHieroglyphs Arabic ArabicUI Armenian Avestan \
    Balinese Bamum BassaVah Batak Bengali BengaliUI Bhaiksuki Brahmi Buginese Buhid \
    CanadianAboriginal Carian CaucasianAlbanian Chakma Cham Cherokee Chorasmian \
    Coptic Cuneiform Cypriot CyproMinoan Deseret Devanagari DevanagariUI Dogra \
    Duployan EgyptianHieroglyphs Elbasan Elymaic Ethiopic Georgian Glagolitic \
    Gothic Grantha Gujarati GujaratiUI GunjalaGondi Gurmukhi GurmukhiUI \
    HanifiRohingya Hanunoo Hatran Hebrew ImperialAramaic IndicSiyaqNumbers \
    InscriptionalPahlavi InscriptionalParthian Javanese Kaithi Kannada KannadaUI \
    Kawi KayahLi Kharoshthi Khmer Khojki Khudawadi Lao Lepcha Limbu LinearA \
    LinearB Lisu Lycian Lydian Mahajani Makasar Malayalam MalayalamUI Mandaic \
    Manichaean Marchen MasaramGondi MayanNumerals MedefaidrinScript MeeteiMayek \
    MendeKikakui Meroitic Miao Modi Mongolian Mro Multani Myanmar MyanmarUI \
    Nabataean Nandinagari Newa NewTaiLue NKo NushuPua NyiakengPuachueHmong Ogham \
    OlChiki OldHungarian OldItalic OldNorthArabian OldPermic OldPersian OldSogdian \
    OldSouthArabian OldTurkic OldUyghur Oriya OriyaUI Osage Osmanya PahawhHmong \
    Palmyrene PauCinHau PhagsPa Phoenician PsalterPahlavi Rejang Runic Samaritan \
    Saurashtra Sharada Shavian Siddham SignWriting Sinhala SinhalaUI Sogdian \
    SoraSompeng Soyombo Sundanese SylotiNagri Syriac SyriacEastern SyriacEstrangela \
    SyriacWestern Tagalog Tagbanwa TaiLe TaiTham TaiViet Takri Tamil TamilSupplement \
    TamilUI Tangsa Telugu TeluguUI Thaana Thai Tifinagh TifinaghAdrar \
    TifinaghAgrawImazighen TifinaghAhaggar TifinaghAir TifinaghAPT TifinaghAzawagh \
    TifinaghGhat TifinaghHawad TifinaghRhissaIxa TifinaghSIL TifinaghTawellemmet \
    Tirhuta Ugaritic Vai Vithkuqi Wancho WarangCiti Yezidi Yi Zanabazar ; do \
    wget -q -O "/usr/share/fonts/truetype/noto-manual/NotoSans${s}-Regular.ttf" \
        "${NB}/NotoSans${s}/NotoSans${s}-Regular.ttf" 2>/dev/null || true ; done

# Inter font
RUN mkdir -p /usr/share/fonts/truetype/inter && \
    wget -q -O /tmp/inter.zip "https://github.com/rsms/inter/releases/download/v4.0/Inter-4.0.zip" && \
    unzip -qo /tmp/inter.zip -d /tmp/inter 2>/dev/null || true && \
    find /tmp/inter -name "*.ttf" -exec cp {} /usr/share/fonts/truetype/inter/ \; 2>/dev/null || true && \
    rm -rf /tmp/inter /tmp/inter.zip || true

# Rebuild font cache
RUN fc-cache -fv && echo "Font count:" && fc-list | wc -l

# ═══════════════════════════════════════════════════════════════════════════
# APPLICATION — all env vars are RUNTIME ONLY
# ═══════════════════════════════════════════════════════════════════════════
WORKDIR /app

# These are infrastructure config (NOT secrets) — fine as defaults
ENV CHROME_BIN=/usr/bin/chromium
ENV CHROME_PATH=/usr/lib/chromium/

COPY --from=builder /quotlylite .
COPY static/ ./static/

EXPOSE 7860

HEALTHCHECK --interval=30s --timeout=10s --retries=3 \
    CMD curl -f http://localhost:7860/ || exit 1

CMD ["./quotlylite"]

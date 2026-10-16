FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

FROM alpine:latest
WORKDIR /app

# poppler-utils menyediakan `pdftoppm` + `pdfinfo`, dipakai fitur Presentasi
# untuk memecah PDF yang diunggah instruktur menjadi satu PNG per halaman.
#
# Font WAJIB ikut dipasang: alpine polos tidak punya font satu pun, sehingga PDF
# yang memakai font standar tanpa menyematkannya (Helvetica/Arial/Times -- umum
# pada ekspor PowerPoint) akan gagal disubstitusi dan teksnya hilang saat
# dirender. Total image 13MB -> ~85MB.
RUN apk add --no-cache poppler-utils ttf-dejavu font-noto fontconfig

COPY --from=builder /app/main .
COPY --from=builder /app/.env .
# Jika ada folder template atau config statis lainnya, bisa dicopy juga.

EXPOSE 7500
CMD ["./main"]

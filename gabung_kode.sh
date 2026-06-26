#!/bin/bash
OUTPUT="semua_kode.txt"
> $OUTPUT

echo "=== MEREKAP KODE BACKEND (GOLANG) ==="
find be -type f -name "*.go" | while read file; do
    echo -e "\n\n// ==========================================" >> $OUTPUT
    echo "// FILE: $file" >> $OUTPUT
    echo "// ==========================================" >> $OUTPUT
    cat "$file" >> $OUTPUT
done

echo "=== MEREKAP KODE FRONTEND (SVELTE & TS) ==="
find fe/src -type f \( -name "*.svelte" -o -name "*.ts" \) | while read file; do
    echo -e "\n\n" >> $OUTPUT
    echo "" >> $OUTPUT
    echo "" >> $OUTPUT
    cat "$file" >> $OUTPUT
done

echo "Berhasil! Seluruh script FE dan BE sudah digabung ke dalam file: $OUTPUT"

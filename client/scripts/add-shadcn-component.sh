#!/bin/bash

set -e

if [ -z "$1" ]; then
  echo "Usage: $0 <component-name>"
  exit 1
fi

bunx --bun shadcn@latest add "$1"

file="src/ui/$1.tsx"

if [ ! -f "$file" ]; then
  echo "Expected generated file not found: $file" >&2
  exit 1
fi

tmp="$(mktemp "${file}.XXXXXX")"
trap 'rm -f "$tmp"' EXIT

sed 's|import { cn } from "src/lib/utils"|import { cn } from "@utils/cn"|g' "$file" >"$tmp"
cat "$tmp" >"$file"

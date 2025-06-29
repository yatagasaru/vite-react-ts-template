#!/bin/bash

if [ -z "$1" ]; then
  echo "Usage: $0 <component-name>"
  exit 1
fi

bunx --bun shadcn@latest add "$1"

sed -i '' 's|import { cn } from "src/lib/utils"|import { cn } from "@utils/cn"|g' "src/ui/$1.tsx"
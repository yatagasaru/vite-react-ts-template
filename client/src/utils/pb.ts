import PocketBase, { type FileOptions } from "pocketbase";

import type { TypedPocketBase } from "@typings/pocketbase";

const pb = new PocketBase(
  import.meta.env.VITE_PB_URL || "/"
) as TypedPocketBase;

const getURL = (
  record: {
    [key: string]: unknown;
  },
  filename: string,
  queryParams?: FileOptions
) => pb.files.getURL(record, filename, queryParams);

export { pb, getURL };

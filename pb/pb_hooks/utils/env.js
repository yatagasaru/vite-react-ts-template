/* Definition of a line, copied from dotenv */
const LINE =
  /(?:^|^)\s*(?:export\s+)?([\w.-]+)(?:\s*=\s*?|:\s+?)(\s*'(?:\\'|[^'])*'|\s*"(?:\\"|[^"])*"|\s*`(?:\\`|[^`])*`|[^#\r\n]+)?\s*(?:#.*)?(?:$|$)/gm;
let envFile, envStr, envPath;

/* Read env file */
try {
  if ($os.getenv("ENV_NAME") === "local") {
    envPath = ".env.pb";
  } else {
    envPath = __hooks + "/.env.pb";
  }

  envFile = $os.readFile(envPath);
  envStr = String.fromCharCode(...envFile).replace(/\r\n?/gm, "\n");
} catch (e) {
  // No .env file, noop
}

if (envFile && envStr) {
  /* Go through each line */
  let match;
  while ((match = LINE.exec(envStr)) != null) {
    const key = match[1];
    let value = (match[2] || "").trim();

    /* Check if double quoted */
    const maybeQuote = value[0];

    /* Remove surrounding quotes */
    value = value.replace(/^(['"`])([\s\S]*)\1$/gm, "$2");

    /* Expand newlines if double quoted */
    if (maybeQuote === '"') {
      value = value.replace(/\\n/g, "\n");
      value = value.replace(/\\r/g, "\r");
    }

    process.env[key] = value;
  }
}

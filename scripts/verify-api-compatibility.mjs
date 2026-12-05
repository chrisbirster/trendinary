import { readFileSync } from "node:fs";
import { isDeepStrictEqual } from "node:util";
import { execFileSync } from "node:child_process";

const specPath = "docs/openapi.yaml";

const baseline = process.argv[2] ?? "v0.9.0";

function fail(message) {
  console.error(`API compatibility: ${message}`);
  process.exit(1);
}

if (!/^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/.test(baseline)) {
  fail("Invalid baseline release tag");
}

function readBaseline() {
  try {
    return JSON.parse(
      execFileSync(
        "git",
        ["show", `${baseline}:${specPath}`],
        {
          encoding: "utf8",
          maxBuffer: 10 * 1024 * 1024,
        },
      ),
    );
  } catch (error) {
    fail(`Cannot read baseline ${baseline}: ${error.message}`);
  }
}

function readCurrent() {
  try {
    return JSON.parse(readFileSync(specPath, "utf8"));
  } catch (error) {
    fail(`Cannot read current spec: ${error.message}`);
  }
}

const previous = readBaseline();
const current = readCurrent();

const violations = [];

function record(path, message) {
  violations.push(`${path}: ${message}`);
}

function preserveEntries(previousEntries, currentEntries, path) {
  for (const [key, value] of Object.entries(previousEntries ?? {})) {
    const location = `${path}/${key}`;

    if (!Object.hasOwn(currentEntries ?? {}, key)) {
      record(location, "existing definition removed");
      continue;
    }

    if (!isDeepStrictEqual(value, currentEntries[key])) {
      record(location, "existing definition modified");
    }
  }
}

if (previous.openapi !== current.openapi) {
  record("openapi", "specification version changed");
}

if (!isDeepStrictEqual(previous.security, current.security)) {
  record("security", "global security policy changed");
}

if (!isDeepStrictEqual(previous.servers, current.servers)) {
  record("servers", "server definitions changed");
}

preserveEntries(
  previous.paths,
  current.paths,
  "paths",
);

for (const [section, definitions] of Object.entries(
  previous.components ?? {},
)) {
  preserveEntries(
    definitions,
    current.components?.[section],
    `components/${section}`,
  );
}

if (violations.length > 0) {
  console.error(
    `API compatibility review required against ${baseline}:`,
  );

  for (const violation of violations) {
    console.error(`- ${violation}`);
  }

  console.error(
    "This conservative guard does not classify all changes " +
      "as semantically breaking. Existing definitions require " +
      "explicit compatibility review before the baseline or " +
      "guard policy is changed.",
  );

  process.exit(1);
}

console.log(
  `API compatibility: existing definitions preserved against ${baseline}`,
);

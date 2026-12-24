import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { readFileSync, mkdirSync, copyFileSync, writeFileSync } from "node:fs";
const version = process.argv[2];
if (!/^v\d+\.\d+\.\d+$/.test(version))
  throw Error("Expected vMAJOR.MINOR.PATCH");
const url = process.env.TERMKIT_REGISTRY_URL || "";
if (url && !/^https:\/\/[a-zA-Z0-9.:/_-]+$/.test(url))
  throw Error("Invalid release registry URL");
const out = "dist/" + version + "/";
mkdirSync(out, { recursive: true });
const sums = [];
function record(file) {
  sums.push(
    createHash("sha256")
      .update(readFileSync(out + file))
      .digest("hex") +
      "  " +
      file,
  );
}
for (const os of ["windows", "linux", "darwin"]) {
  for (const arch of ["amd64", "arm64"]) {
    const file =
      "termkit-" +
      version +
      "-" +
      os +
      "-" +
      arch +
      (os === "windows" ? ".exe" : "");
    console.log("Building " + file);
    execFileSync(
      "go",
      [
        "build",
        "-trimpath",
        "-buildvcs=false",
        "-ldflags",
        "-s -w -X main.version=" + version + " -X main.defaultRegistry=" + url,
        "-o",
        out + file,
        "./cmd/termkit",
      ],
      {
        stdio: "inherit",
        env: { ...process.env, CGO_ENABLED: "0", GOOS: os, GOARCH: arch },
      },
    );
    record(file);
  }
}
copyFileSync("public/registry/v1/index.json", out + "index.json");
record("index.json");
writeFileSync(out + "SHA256SUMS", sums.join("\n") + "\n");

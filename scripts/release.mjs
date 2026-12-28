import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  readFileSync,
  mkdirSync,
  copyFileSync,
  writeFileSync,
  readdirSync,
} from "node:fs";
import { join } from "node:path";
const version = process.argv[2];
if (!/^v\d+\.\d+\.\d+$/.test(version))
  throw Error("Expected vMAJOR.MINOR.PATCH");
const url =
  process.env.TERMKIT_REGISTRY_URL ||
  "https://termkit-five.vercel.app/registry/v1/index.json";
if (url && !/^https:\/\/[a-zA-Z0-9.:/_-]+$/.test(url))
  throw Error("Invalid release registry URL");
const out = "dist/" + version + "/";
mkdirSync(out, { recursive: true });
const sums = [];
const modules = new Map([
  ["Go", execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()],
]);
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
    const env = { ...process.env, CGO_ENABLED: "0", GOOS: os, GOARCH: arch };
    const deps = execFileSync(
      "go",
      [
        "list",
        "-deps",
        "-f",
        "{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}|{{.Dir}}{{end}}{{end}}",
        "./cmd/termkit",
      ],
      { env, encoding: "utf8" },
    );
    for (const line of deps.split(/\r?\n/).filter(Boolean)) {
      const [id, path] = line.split("|");
      modules.set(id, path);
    }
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
        env,
      },
    );
    record(file);
  }
}
const notices = [];
for (const [id, path] of modules) {
  const files = readdirSync(path).filter((name) =>
    /^(license|copying|notice)(\.(md|txt))?$/i.test(name),
  );
  if (!files.length) throw Error("Missing license for " + id);
  for (const name of files)
    notices.push(id + "\n\n" + readFileSync(join(path, name), "utf8"));
}
writeFileSync(out + "THIRD-PARTY-NOTICES.txt", notices.join("\n\n"));
record("THIRD-PARTY-NOTICES.txt");
copyFileSync("LICENSE", out + "LICENSE");
record("LICENSE");
copyFileSync("public/registry/v1/index.json", out + "index.json");
record("index.json");
writeFileSync(out + "SHA256SUMS", sums.join("\n") + "\n");

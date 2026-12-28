import {
  readFileSync,
  readdirSync,
  mkdirSync,
  writeFileSync,
  lstatSync,
} from "node:fs";
import { createHash } from "node:crypto";
const digest = (data) => createHash("sha256").update(data).digest("hex");
const seen = new Set();
const items = [];
const repository = process.env.GITHUB_REPOSITORY ||
  [process.env.VERCEL_GIT_REPO_OWNER,process.env.VERCEL_GIT_REPO_SLUG].join("/");
const commit = process.env.GITHUB_SHA || process.env.VERCEL_GIT_COMMIT_SHA;
for (const root of ["components", "community"]) {
  for (const slug of readdirSync(root).sort()) {
    const dir = root + "/" + slug;
    if (
      !lstatSync(dir).isDirectory() ||
      seen.has(slug) ||
      !/^[a-z][a-z0-9-]{0,47}$/.test(slug)
    )
      throw Error("Duplicate or invalid ID " + slug);
    seen.add(slug);
    function read(file) {
      const path = dir + "/" + file;
      if (!lstatSync(path).isFile())
        throw Error("Expected regular file " + path);
      return readFileSync(path, "utf8").replaceAll("\r\n", "\n");
    }
    const meta = JSON.parse(read("component.json"));
    const source = read("component.go");
    if (
      !read("component_test.go").includes("func Test") ||
      meta.slug !== slug ||
      !/^\d+\.\d+\.\d+$/.test(meta.version) ||
      !["name", "description", "author", "category", "keys"].every(
        (k) => typeof meta[k] === "string" && meta[k].trim(),
      )
    )
      throw Error("Incomplete component " + slug);
    const pkg = source.match(/^package ([a-z][a-z0-9_]*)$/m)?.[1];
    if (!pkg || pkg === "main") throw Error("Missing package in " + slug);
    items.push({
      ...(/^[\w-]+\/[\w.-]+$/.test(repository) && /^[a-f0-9]{40}$/.test(commit)
        ? { origin: { repository, commit, path: dir + "/component.go" } }
        : {}),
      slug,
      name: meta.name,
      description: meta.description,
      category: meta.category,
      version: meta.version,
      author: meta.author,
      package: pkg,
      sha256: digest(source),
      source,
    });
  }
}
const data =
  JSON.stringify({ schema: 1, framework: "bubbletea/v2", items }, null, 2) +
  "\n";
const hash = digest(data);
const out = "public/registry/v1";
mkdirSync(out, { recursive: true });
writeFileSync(out + "/index.json", data);
writeFileSync(out + "/index.sha256", hash + "  index.json\n");
console.log(items.length + " components, SHA-256 " + hash);

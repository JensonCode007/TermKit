import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

const git = (...args) => execFileSync("git", args, {encoding:"utf8"});
const digest = data => createHash("sha256").update(data).digest("hex");

export async function trace(items, repository, lookup) {
  if (!/^[\w-]+\/[\w.-]+$/.test(repository)) throw Error("Invalid repository");
  const accounts = new Map();
  for (const item of items) {
    if (!/^[a-z][a-z0-9-]{0,47}$/.test(item.slug)) throw Error("Invalid slug");
    const path = item.origin?.path;
    if (!["components","community"].some(root => path === root + "/" + item.slug + "/component.go"))
      throw Error("Missing source path for " + item.slug);
    const commit = git("log","-1","--format=%H","--",path).trim();
    if (!/^[0-9a-f]{40}$/.test(commit)) throw Error("Missing history for " + path);
    const source = git("show",commit + ":" + path).replaceAll("\r\n","\n");
    if (source !== item.source || digest(source) !== item.sha256)
      throw Error("Source differs from commit for " + path);
    if (!accounts.has(commit)) accounts.set(commit,await lookup(commit));
    const author = accounts.get(commit);
    item.origin = {repository, commit, path};
    if (author) {
      if (!Number.isSafeInteger(author.id) || author.id <= 0 ||
          !/^[a-zA-Z0-9-]+(\[bot\])?$/.test(author.login)) throw Error("Invalid GitHub account");
      Object.assign(item.origin,{login:author.login,userID:author.id});
    }
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const {GITHUB_REPOSITORY:repo, GH_TOKEN:token, GITHUB_SHA:sha} = process.env;
  if (!token || git("rev-parse","HEAD").trim() !== sha || git("rev-parse","--is-shallow-repository").trim() !== "false")
    throw Error("Provenance requires a full checkout at the workflow commit and a read token");
  const dir = "out/registry/v1/";
  const index = JSON.parse(readFileSync(dir+"index.json","utf8"));
  await trace(index.items,repo,async commit => {
    const response = await fetch("https://api.github.com/repos/"+repo+"/commits/"+commit,{
      headers:{Authorization:"Bearer "+token}, redirect:"error", signal:AbortSignal.timeout(20000)
    });
    if (!response.ok) throw Error("Commit lookup failed: "+response.status);
    const result = await response.json();
    if (result.sha !== commit) throw Error("Commit mismatch");
    return result.author;
  });
  const data = JSON.stringify(index,null,2)+"\n";
  writeFileSync(dir+"index.json",data);
  writeFileSync(dir+"index.sha256",digest(data)+"  index.json\n");
}

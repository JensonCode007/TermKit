import test from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { trace } from "./provenance.mjs";

test("source commit attribution is independent of manifest credit", async () => {
  const path = "community/confirm/component.go";
  const git = (...args) => execFileSync("git",args,{encoding:"utf8"});
  const source = git("show","HEAD:"+path).replaceAll("\r\n","\n");
  const item = {slug:"confirm",author:"Example",source,origin:{path},
    sha256:createHash("sha256").update(source).digest("hex")};
  const commit = git("log","-1","--format=%H","--",path).trim();
  const repo = "example/gallery";
  await trace([item],repo,async () => ({login:"contributor",id:123}));
  assert.deepEqual(item.origin,{repository:repo,commit,path,login:"contributor",userID:123});
  assert.equal(item.author,"Example");
  await trace([item],repo,async () => null);
  assert.deepEqual(item.origin,{repository:repo,commit,path});
  await assert.rejects(trace([{...item,source:source+" "}],repo,async()=>null),/differs/);
  await assert.rejects(trace([{...item,origin:{path:"wrong"}}],repo,async()=>null),/path/);
});

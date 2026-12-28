// Run only for reviewed packages. Hosting builds consume JSON and never run Go.
import { execFileSync } from "node:child_process";
import {
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";
import { createHash } from "node:crypto";

const go = (...args) =>
  execFileSync("go", args, { timeout: 120000, encoding: "utf8" });
go("run", "-mod=readonly", "./cmd/audit");
const entries = ["components", "community"].flatMap((root) =>
  readdirSync(root)
    .sort()
    .map((id) => {
      if (!/^[a-z][a-z0-9-]{0,47}$/.test(id))
        throw Error("Invalid component ID");
      const path = root + "/" + id;
      const source = readFileSync(path + "/component.go", "utf8").replaceAll(
        "\r\n",
        "\n",
      );
      return {
        id,
        path,
        hash: createHash("sha256").update(source).digest("hex"),
      };
    }),
);
const temp = mkdtempSync(".preview-");
try {
  const runner = join(temp, "capture.go");
  writeFileSync(
    runner,
    `package main
import (
 "encoding/json"
 "os"
 "strings"
 "github.com/charmbracelet/x/ansi"
 ${entries.map(({ path }, i) => "c" + i + ' "termkit.local/gallery/' + path + '"').join("\n")}
)
func main(){
 frames:=map[string]string{}
 ${entries.map(({ id }, i) => 'frames["' + id + '"]=strings.TrimRight(ansi.Strip(c' + i + '.New().View().Content),"\\n")').join("\n")}
 if err:=json.NewEncoder(os.Stdout).Encode(frames);err!=nil{panic(err)}
}`,
  );
  const frames = JSON.parse(go("run", "-mod=readonly", runner));
  const snapshots = Object.fromEntries(
    entries.map(({ id, hash }) => {
      const text = frames[id];
      if (
        !text?.trim() ||
        text.length > 4096 ||
        /[\x00-\x08\x0b-\x1f\x7f]/.test(text)
      )
        throw Error("Invalid initial view for " + id);
      return [id, { hash, text }];
    }),
  );
  const target = "app/previews.json",
    data = JSON.stringify(snapshots, null, 2) + "\n";
  if (process.argv.includes("--check")) {
    if (readFileSync(target, "utf8").replaceAll("\r\n", "\n") !== data)
      throw Error("Run npm run previews and commit app/previews.json");
  } else writeFileSync(target, data);
  console.log("Verified " + entries.length + " Go previews");
} finally {
  rmSync(temp, { recursive: true, force: true });
}

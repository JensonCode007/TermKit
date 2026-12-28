import { readFileSync, readdirSync } from "node:fs";
import Gallery from "./gallery";
import snapshots from "./previews.json";
import { createHash } from "node:crypto";

export default function Page() {
  const order = ["spinner", "progress", "select", "input", "status"];
  const items = ["components", "community"].flatMap((root) =>
    readdirSync(root)
      .sort(
        (a, b) => ((order.indexOf(a) + 6) % 6) - ((order.indexOf(b) + 6) % 6),
      )
      .map((slug) => {
        const read = (file: string) =>
          readFileSync(root + "/" + slug + "/" + file, "utf8");
        const meta = JSON.parse(read("component.json"));
        if (
          meta.slug !== slug ||
          !/^[-a-z0-9]+$/.test(slug) ||
          !["name", "category", "description", "keys", "author"].every(
            (k) => typeof meta[k] === "string" && meta[k].trim(),
          )
        )
          throw Error("Invalid metadata in " + slug);
        const source = read("component.go").replaceAll("\r\n", "\n");
        const preview = snapshots[slug as keyof typeof snapshots];
        if (
          !preview ||
          preview.hash !== createHash("sha256").update(source).digest("hex")
        )
          throw Error(
            "Missing or stale preview for " + slug + ". Run npm run previews.",
          );
        return {
          ...meta,
          snapshot: preview.text,
          packageName: source.match(/^package (\w+)$/m)?.[1],
          bundled: root === "components",
          source,
        };
      }),
  );
  return <Gallery items={items} />;
}

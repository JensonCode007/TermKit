import { readFileSync, readdirSync } from "node:fs";
import Gallery from "./gallery";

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
        return {
          ...meta,
          bundled: root === "components",
          source: read("component.go"),
        };
      }),
  );
  return <Gallery items={items} />;
}

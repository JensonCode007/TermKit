"use client";

import { useState } from "react";
import { Download, ArrowUpRight } from "lucide-react";

const version = "v0.5.0";
export const repo = "https://github.com/JensonCode007/TermKit";
const assets = repo + "/releases/download/" + version + "/";
const systems = { Windows: "windows", macOS: "darwin", Linux: "linux" };
type Platform = keyof typeof systems;
export default function Downloads() {
  const [os, setOS] = useState<Platform>("Windows");
  const [arm, setArm] = useState(false);
  const file =
    "termkit-" +
    version +
    "-" +
    systems[os] +
    "-" +
    (arm ? "arm64" : "amd64") +
    (os === "Windows" ? ".exe" : "");
  return (
    <div className="downloads">
      <span className="eyebrow">TERMKIT / {version}</span>
      <h2>Download TermKit</h2>
      <p>
        Choose your computer. You can explore components and style your prompt
        without installing Go.
      </p>
      <div className="choices" role="group" aria-label="Operating system">
        {(Object.keys(systems) as Platform[]).map((name) => (
          <button
            key={name}
            aria-pressed={os === name}
            onClick={() => {
              setOS(name);
              setArm(name === "macOS");
            }}
          >
            {name}
          </button>
        ))}
      </div>
      <div className="choices" role="group" aria-label="Processor">
        <button aria-pressed={!arm} onClick={() => setArm(false)}>
          {os === "macOS" ? "Intel" : "Intel / AMD"}
        </button>
        <button aria-pressed={arm} onClick={() => setArm(true)}>
          {os === "macOS" ? "Apple silicon" : "ARM64"}
        </button>
      </div>
      <p>
        {os === "Windows"
          ? "Check System type under Settings → System → About. For an x64-based PC, choose Intel / AMD."
          : os === "macOS"
            ? "Open About This Mac. For an Apple M-series chip, choose Apple silicon."
            : "Run uname -m. Choose ARM64 for aarch64 or Intel / AMD for x86_64."}
      </p>
      <a className="primary" href={assets + file}>
        <Download />
        Download for {os}
      </a>
      <small>{file}</small>
      <div className="resource-links">
        <a href={repo + "/blob/" + version + "/docs/install.md"}>
          Setup and verification <ArrowUpRight />
        </a>
        <a href={assets + "SHA256SUMS"}>Checksums</a>
        <a href={repo + "/releases/tag/" + version}>Release notes</a>
      </div>
      <p>
        These builds have no Apple or Windows code signature. Check the file
        before running it.
      </p>
      <h3>Start here</h3>
      {os === "Windows" ? (
        <p>
          Open the downloaded file, then press <strong>F2</strong> to design
          your prompt. To browse components, use the arrow keys and Enter.
        </p>
      ) : (
        <>
          <p>
            Open a terminal in the download folder and run these two commands.
          </p>
          <pre>{"chmod +x ./" + file + "\n./" + file + " personalize"}</pre>
        </>
      )}
      <p>To compile your own components, install Go 1.27.5 or later.</p>
    </div>
  );
}

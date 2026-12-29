"use client";
import { useEffect, useRef, useState } from "react";
import { Pause, Play, RotateCcw, ArrowRight } from "lucide-react";
import frames from "./session.json";
import designer from "./designer.json";
import { Copy, Check } from "lucide-react";

function usePlayback(length: number, period: number) {
  const ref = useRef<HTMLDivElement>(null);
  const [visible, setVisible] = useState(false);
  const [playing, play] = useState(false);
  const [time, seek] = useState(0);
  const [reduced, reduce] = useState(false);
  useEffect(() => {
    const media = matchMedia("(prefers-reduced-motion: reduce)");
    function motion() {
      reduce(media.matches);
      play(!media.matches);
    }
    motion();
    media.addEventListener("change", motion);
    const observer = new IntersectionObserver(
      ([entry]) => setVisible(entry.isIntersecting),
      { threshold: 0.15 },
    );
    observer.observe(ref.current!);
    return () => {
      observer.disconnect();
      media.removeEventListener("change", motion);
    };
  }, []);
  useEffect(() => {
    if (!visible || !playing) return;
    const timer = setInterval(() => {
      if (!document.hidden) seek((t) => (t + 1) % length);
    }, period);
    return () => clearInterval(timer);
  }, [visible, playing, period, length]);
  return { ref, time, seek, playing, play, reduced };
}

const shapes = ["Butterfly", "Bloom", "Orbit"];

const designSteps = [
  [
    "Try a look",
    "Use ↑ ↓ to pick a setting and ← → to change it. Press Enter to try the prompt temporarily. Type exit to come back.",
  ],
  [
    "Keep it",
    "Press A. Choose Apply PowerShell prompt for the text before each command, or Apply Windows Terminal theme for the colors. Press Enter, then open a new tab.",
  ],
  [
    "Undo it",
    "Open the designer again and press A. Pick the matching Restore option and press Enter. TermKit uses your backup to bring the old look back.",
  ],
];

export function Personalize({ download }: { download: () => void }) {
  const { ref, time, seek, play, playing } = usePlayback(180, 125);
  const [copy, setCopy] = useState("Copy command");
  const step = time < 84 ? 0 : time < 132 ? 1 : 2;
  const index =
    step === 0
      ? Math.min(10, Math.floor(time / 6))
      : step === 1
        ? time < 108
          ? 11
          : 12
        : time < 156
          ? 13
          : 14;
  const command = "termkit personalize";
  return (
    <section id="customize">
      <span className="eyebrow">TERMINAL CUSTOMIZATION</span>
      <h2>Make your terminal yours</h2>
      <p className="intro">
        Change the colors, show the time or display just the current folder
        instead of its full path. This demo is a replay. It won’t change
        anything on your computer.
      </p>
      <div className="launch">
        <button onClick={download}>Download TermKit</button>
        <span>
          On Windows, open the downloaded file and press <strong>F2</strong>. No
          coding required.
        </span>
      </div>
      <div className="launch">
        <span>Already installed on your PATH? Run this in your terminal.</span>
        <button
          title={copy}
          onClick={async () => {
            try {
              await navigator.clipboard.writeText(command);
              setCopy("Copied");
            } catch {
              setCopy("Select the command to copy it manually");
            }
            window.setTimeout(() => setCopy("Copy command"), 2500);
          }}
        >
          <code>{command}</code>
          {copy === "Copied" ? <Check /> : <Copy />}
          <span aria-live="polite">
            {copy === "Copy command"
              ? "Copy"
              : copy === "Copied"
                ? "Copied"
                : "Copy manually"}
          </span>
        </button>
      </div>
      <div className="walk" ref={ref}>
        <ol>
          {designSteps.map(([name, desc], i) => (
            <li key={name}>
              <button
                aria-current={i === step ? "step" : undefined}
                onClick={() => {
                  seek([60, 84, 132][i]);
                  play(false);
                }}
              >
                <span>{i + 1}</span>
                <div>
                  <h3>{name}</h3>
                  <p>{desc}</p>
                </div>
              </button>
            </li>
          ))}
        </ol>
        <p className="step-caption">{designSteps[step][1]}</p>
        <div
          className={"screen designer " + (index === 0 ? "midnight" : "lagoon")}
        >
          <div className="screen-top">
            PowerShell / {designSteps[step][0]}
            <button
              aria-label={playing ? "Pause designer" : "Play designer"}
              onClick={() => play(!playing)}
            >
              {playing ? <Pause /> : <Play />}
            </button>
            <button
              aria-label="Replay designer"
              onClick={() => {
                seek(0);
                play(true);
              }}
            >
              <RotateCcw />
            </button>
          </div>
          <pre>
            {designer[index].split("\n").map((line, i) => (
              <span
                key={i}
                className={
                  line.startsWith("›")
                    ? "cursor-line"
                    : i === 0 || (step === 0 && i >= 7)
                      ? "accent"
                      : ""
                }
              >
                {line + "\n"}
              </span>
            ))}
          </pre>
          <div className="key-hint">
            {step === 0
              ? "↑ ↓ Pick   ← → Change   Enter Try"
              : "A Apply / restore   Enter Confirm"}
          </div>
          <div className="track">
            <div style={{ width: ((time + 1) / 180) * 100 + "%" }} />
          </div>
        </div>
      </div>
      <p className="hint">
        <strong>On Mac or Linux?</strong> Choose Bash or Zsh in the designer.
        Press Enter to try it or E to export the files. Automatic setup and
        restore are currently available on Windows.
      </p>
    </section>
  );
}
function path(index: number) {
  const points: number[] = [];
  let minX = Infinity,
    maxX = -Infinity,
    minY = Infinity,
    maxY = -Infinity;
  const coords = Array.from({ length: 2500 }, (_, i) => {
    const t = (i / 2499) * Math.PI * 2 * (index === 0 ? 6 : 1);
    const r =
      Math.exp(Math.cos(t)) - 2 * Math.cos(4 * t) + Math.sin(t / 12) ** 5;
    const x =
      index === 0
        ? Math.sin(t) * r
        : index === 1
          ? Math.cos(t) * Math.cos(5 * t)
          : Math.sin(3 * t);
    const y =
      index === 0
        ? -Math.cos(t) * r
        : index === 1
          ? Math.sin(t) * Math.cos(5 * t)
          : Math.sin(4 * t);
    minX = Math.min(x, minX);
    maxX = Math.max(x, maxX);
    minY = Math.min(y, minY);
    maxY = Math.max(y, maxY);
    return [x, y];
  });
  for (const [x, y] of coords) {
    const pos =
      Math.round((46 * (x - minX)) / (maxX - minX)) +
      48 * Math.round((18 * (y - minY)) / (maxY - minY));
    if (pos !== points.at(-1)) points.push(pos);
  }
  return points;
}
const trails = shapes.map((_, i) => path(i));
export function Sketch() {
  const [shape, choose] = useState(0);
  const { ref, time, seek, playing, play, reduced } = usePlayback(175, 50);
  const points = trails[shape];
  const n =
    reduced && !playing
      ? points.length
      : Math.min(points.length, Math.ceil(((time + 1) * points.length) / 125));
  const grid = Array<string>(48 * 19).fill(" ");
  for (let i = 0; i < n; i++) {
    const p = points[i];
    grid[p] = grid[p] === " " ? "*" : grid[p] === "*" ? "o" : "@";
  }
  if (n < points.length) grid[points[n - 1]] = "#";
  const text = Array.from({ length: 19 }, (_, i) =>
    grid.slice(48 * i, 48 * i + 48).join(""),
  ).join("\n");
  return (
    <div ref={ref} className="sketch">
      <div>
        <span className="eyebrow">ASCII ART</span>
        <h3>{shapes[shape]}</h3>
        <div className="tools">
          <button
            aria-label={playing ? "Pause drawing" : "Play drawing"}
            onClick={() => play(!playing)}
          >
            {playing ? <Pause /> : <Play />}
          </button>
          <button
            aria-label="Redraw"
            onClick={() => {
              seek(0);
              play(true);
            }}
          >
            <RotateCcw />
          </button>
          <button
            onClick={() => {
              choose((shape + 1) % shapes.length);
              seek(0);
            }}
          >
            Next <ArrowRight />
          </button>
        </div>
      </div>
      <pre aria-hidden="true">{text}</pre>
    </div>
  );
}

const steps = [
  ["Create", "Start with a Go component, a test and a JSON manifest."],
  ["Edit live", "Change the message and watch the running preview update."],
  [
    "Export",
    "Press Ctrl+S, choose a folder and press Enter to save editable Go source.",
  ],
];
const stops = [0, 28, 70];
export function Walkthrough() {
  const { ref, time, playing, play, seek } = usePlayback(106, 125);
  const step = time < 28 ? 0 : time < 70 ? 1 : 2;
  const frame =
    step === 1
      ? Math.min(frames.length - 3, Math.floor((time - 28) / 2))
      : time < 82
        ? frames.length - 2
        : frames.length - 1;
  return (
    <section id="workflow">
      <span className="eyebrow">TERMINAL WALKTHROUGH</span>
      <h2>From a folder to a component</h2>
      <div className="walk" ref={ref}>
        <ol>
          {steps.map(([name, desc], i) => (
            <li key={name}>
              <button
                aria-current={step === i ? "step" : undefined}
                onClick={() => {
                  seek(stops[i] + [0, 25, 16][i]);
                  play(false);
                }}
              >
                <span>{i + 1}</span>
                <div>
                  <h3>{name}</h3>
                  <p>{desc}</p>
                </div>
              </button>
            </li>
          ))}
        </ol>
        <p className="step-caption">{steps[step][1]}</p>
        <div className="screen">
          <div className="screen-top">
            greeting / {steps[step][0]}
            <button
              aria-label={playing ? "Pause walkthrough" : "Play walkthrough"}
              onClick={() => play(!playing)}
            >
              {playing ? <Pause /> : <Play />}
            </button>
            <button
              aria-label="Replay walkthrough"
              onClick={() => {
                seek(0);
                play(true);
              }}
            >
              <RotateCcw />
            </button>
          </div>
          {step === 0 ? (
            <pre>
              <b>$ termkit create greeting</b>
              {
                "\nCreated greeting\n\ngreeting/\n  ├─ component.go\n  ├─ component.json\n  ├─ component_test.go\n  └─ README.md"
              }
            </pre>
          ) : (
            <pre>
              {frames[frame].split("\n").map((line, i) => (
                <span
                  key={i}
                  className={
                    line.startsWith("›") ||
                    line.startsWith("Created") ||
                    line === "Live preview"
                      ? "accent"
                      : ""
                  }
                >
                  {line + "\n"}
                </span>
              ))}
            </pre>
          )}
          <div className="track">
            <div style={{ width: ((time + 1) / 106) * 100 + "%" }} />
          </div>
        </div>
      </div>
      <p className="hint">
        Try it with <code>termkit live greeting --trust</code> after reviewing
        the generated Go code.
      </p>
    </section>
  );
}

export function Composer() {
  const [wide, setWide] = useState(false);
  const [stack, setStack] = useState(false);
  const [swap, setSwap] = useState(false);
  const actions = [
    { name: "Resize", active: wide, toggle: setWide },
    { name: "Stack", active: stack, toggle: setStack },
    { name: "Swap panels", active: swap, toggle: setSwap },
  ];
  return (
    <section id="composer">
      <span className="eyebrow">PHASE 2 · VISUAL COMPOSER</span>
      <h2>Build a terminal layout</h2>
      <div className="compose-demo">
        <div>
          <p>Try the layout controls here. In the terminal, press T to choose from five starter templates, P to style a panel and E to connect events. Export your design as a runnable Go project.</p>
          <div className="compose-tools">
            {actions.map(({ name, active, toggle }) => (
              <button key={name} aria-pressed={active} onClick={() => toggle(!active)}>{name}</button>
            ))}
          </div>
          <p>Run from the repository root with Go 1.27.5 or later. The v0.5.0 download predates the composer.</p>
          <code>go run ./cmd/termkit compose</code>
          <a href="https://github.com/JensonCode007/TermKit/blob/main/docs/compose.md">Composer guide <ArrowRight /></a>
          <a href="https://github.com/JensonCode007/TermKit#phase-2-roadmap">Phase 2 roadmap <ArrowRight /></a>
        </div>
        <div className="compose-screen" data-stack={stack} data-wide={wide}>
          <div><b>› Spinner</b><span>⠋ Installing…</span></div>
          <div style={{order: swap ? 2 : 1}}><b>Progress</b><i />70%</div>
          <div style={{order: swap ? 1 : 2}}><b>Status</b>API · Online<br />Worker · Online</div>
        </div>
      </div>
    </section>
  );
}

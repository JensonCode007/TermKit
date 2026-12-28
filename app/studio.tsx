"use client";
import { useEffect, useRef, useState } from "react";
import { Pause, Play, RotateCcw, ArrowRight } from "lucide-react";
import frames from "./session.json";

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

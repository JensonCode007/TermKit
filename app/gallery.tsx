"use client";
import Stack from "./stack";
import Downloads, { repo } from "./downloads";
import { Sketch, Walkthrough, Personalize, Composer } from "./studio";
import { useEffect, useRef, useState } from "react";
import {
  ArrowUpRight,
  Download,
  Check,
  Copy,
  Search,
  LayoutGrid,
  List,
  Terminal,
  Sun,
  Moon,
  X,
  ArrowRight,
  CodeXml,
  RotateCcw,
  Users,
} from "lucide-react";

type Item = {
  snapshot: string;
  packageName: string;
  slug: string;
  name: string;
  description: string;
  category: string;
  source: string;
  keys: string;
  author: string;
  version: string;
  bundled: boolean;
};
const options = ["Production", "Staging", "Development"];
function Preview({ item, live = false }: { item: Item; live?: boolean }) {
  const { slug, snapshot } = item;
  const [frame, setFrame] = useState(0);
  const [progress, setProgress] = useState(70);
  const [index, setIndex] = useState(0);
  const [done, setDone] = useState(false);
  const [value, setValue] = useState("");
  useEffect(() => {
    if (
      slug !== "spinner" ||
      matchMedia("(prefers-reduced-motion: reduce)").matches
    )
      return;
    const id = setInterval(() => {
      if (!document.hidden) setFrame((f) => (f + 1) % 10);
    }, 100);
    return () => clearInterval(id);
  }, [slug]);
  const n = Math.floor((progress * 24) / 100);
  return (
    <div
      className={"stage " + slug}
      tabIndex={live ? 0 : undefined}
      autoFocus={live}
      onKeyDown={(e) => {
        if (!live || e.target !== e.currentTarget) return;
        const key = e.key;
        if (key.startsWith("Arrow") || key === " " || key === "Enter")
          e.preventDefault();
        if (slug === "confirm") {
          if (key.toLowerCase() === "y") setValue("Yes");
          if (key.toLowerCase() === "n") setValue("No");
          if (key === "Backspace") setValue("");
        }
        if (slug === "progress")
          setProgress((p) =>
            Math.max(
              0,
              Math.min(
                100,
                p + (key === "ArrowRight" ? 5 : key === "ArrowLeft" ? -5 : 0),
              ),
            ),
          );
        if (slug === "select" && !done)
          setIndex(
            (i) =>
              (i + (key === "ArrowUp" ? 2 : key === "ArrowDown" ? 1 : 0)) % 3,
          );
        if (
          (key === "Enter" && ["input", "select"].includes(slug)) ||
          (key === " " && slug === "status")
        )
          setDone(!done);
        if (slug === "input" && !done && !e.ctrlKey && !e.metaKey) {
          if (key === "Backspace") setValue([...value].slice(0, -1).join(""));
          else if ([...key].length === 1 && [...value].length < 24)
            setValue(value + key);
        }
      }}
    >
      <div className="terminal-window">
        <span className="lights" aria-hidden>
          <i />
          <i />
          <i />
        </span>
        {!live ? (
          <div className="capture">
            {snapshot.split("\n").map((line, i) => (
              <div key={i} className={line.startsWith("❯") ? "picked" : ""}>
                {slug === "spinner" ? (
                  <>
                    <b>{"⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"[frame]}</b>
                    {line.slice(1)}
                  </>
                ) : (
                  line
                )}
              </div>
            ))}
          </div>
        ) : (
          <>
            {slug === "spinner" ? (
              <div className="flex items-center gap-3">
                <b className="text-2xl">{"⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"[frame]}</b>Installing
                packages...
              </div>
            ) : slug === "progress" ? (
              <div className="flex gap-3 items-center">
                <div className="bar">
                  {Array.from({ length: 24 }, (_, i) => (
                    <i key={i} className={i < n ? "lit" : ""} />
                  ))}
                </div>
                <b>{progress}%</b>
              </div>
            ) : slug === "select" ? (
              done ? (
                <b>✓ {options[index]}</b>
              ) : (
                <div className="menu">
                  Select environment
                  {options.map((o, i) => (
                    <div
                      key={o}
                      className={i === index ? "selected" : ""}
                      onClick={() => {
                        if (live) {
                          setIndex(i);
                          setDone(true);
                        }
                      }}
                    >
                      {i === index ? "❯ " : "  "}
                      {o}
                    </div>
                  ))}
                </div>
              )
            ) : slug === "input" ? (
              done ? (
                <b>✓ {value}</b>
              ) : (
                <div>
                  Project name
                  <br />
                  <b>❯ </b>
                  {value}
                  <b>▌</b>
                </div>
              )
            ) : slug === "confirm" ? (
              <div>
                Continue with installation? <b>{value || "[y/n]"}</b>
              </div>
            ) : slug === "status" ? (
              <div className="panel">
                API <b>● Online</b>
                <br />
                Worker{" "}
                {done ? (
                  <span style={{ color: "#ffbd75" }}>● Offline</span>
                ) : (
                  <b>● Online</b>
                )}
              </div>
            ) : (
              <div className="capture">{snapshot}</div>
            )}
          </>
        )}
      </div>
      {live && (
        <div className="demo-actions">
          {slug === "progress" && (
            <>
              <button onClick={() => setProgress(Math.max(0, progress - 5))}>
                − 5%
              </button>
              <button onClick={() => setProgress(Math.min(100, progress + 5))}>
                + 5%
              </button>
            </>
          )}
          {slug === "confirm" &&
            ["Yes", "No"].map((answer) => (
              <button key={answer} onClick={() => setValue(answer)}>
                {answer}
              </button>
            ))}
          {slug === "status" && (
            <button onClick={() => setDone(!done)}>Toggle worker</button>
          )}
          {slug === "input" && !done && (
            <input
              aria-label="Project name"
              placeholder="Type a name"
              value={value}
              maxLength={24}
              onChange={(e) => setValue(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") setDone(true);
              }}
            />
          )}
        </div>
      )}
    </div>
  );
}
function Clipboard({ value }: { value: string }) {
  const [state, set] = useState("Copy code");
  return (
    <button
      className="icon"
      title={state}
      aria-label={state}
      onClick={async () => {
        try {
          await navigator.clipboard.writeText(value);
          set("Copied");
        } catch {
          set("Copy failed");
        }
        setTimeout(() => set("Copy code"), 1800);
      }}
    >
      {state === "Copied" ? <Check /> : <Copy />}
      {state !== "Copy code" && <small role="status">{state}</small>}
    </button>
  );
}
export default function Gallery({ items }: { items: Item[] }) {
  const [filter, setFilter] = useState("All");
  const [query, setQuery] = useState("");
  const [list, setList] = useState(false);
  const [light, setLight] = useState(true);
  const [active, setActive] = useState<
    Item | "Downloads" | "Docs" | "Contribute" | null
  >(null);
  const [source, setSource] = useState(false);
  const [reset, setReset] = useState(0);
  const modal = useRef<HTMLDialogElement>(null);
  const search = useRef<HTMLInputElement>(null);
  function open(item: NonNullable<typeof active>) {
    setActive(item);
    setSource(false);
  }
  useEffect(() => {
    if (active) {
      modal.current?.showModal();
      if (modal.current) modal.current.scrollTop = 0;
      modal.current?.querySelector<HTMLElement>(".stage")?.focus();
    }
  }, [active, source, reset]);
  useEffect(() => {
    setLight(localStorage.theme !== "dark");
    function shortcut(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && e.key === "k") {
        e.preventDefault();
        modal.current?.close();
        search.current?.focus();
      }
    }
    window.addEventListener("keydown", shortcut);
    return () => window.removeEventListener("keydown", shortcut);
  }, []);
  const shown = items.filter(
    (i) =>
      (filter === "All" || filter === i.category) &&
      [i.name, i.description, i.category, i.author]
        .join(" ")
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  );
  return (
    <main
      className={light ? "light" : ""}
      onClick={(event) => {
        if (
          event.metaKey ||
          event.ctrlKey ||
          event.shiftKey ||
          event.altKey ||
          matchMedia("(prefers-reduced-motion: reduce)").matches
        )
          return;
        const link = (event.target as Element).closest<HTMLAnchorElement>(
          'a[href^="#"]',
        );
        const target = link && document.getElementById(link.hash.slice(1));
        if (!target) return;
        const observer = new IntersectionObserver(
          ([entry]) => {
            if (!entry.isIntersecting) return;
            observer.disconnect();
            target.animate(
              [
                { opacity: 0.56, transform: "translateY(8px)" },
                { opacity: 1, transform: "translateY(0)" },
              ],
              { duration: 550, easing: "ease-out" },
            );
          },
          { rootMargin: "0px 0px -22% 0px" },
        );
        observer.observe(target);
        window.setTimeout(() => observer.disconnect(), 2000);
      }}
    >
      <header>
        <div className="wrap flex items-center">
          <a href="./" className="brand">
            <span>
              <Terminal />
            </span>
            TermKit
          </a>
          <nav>
            <a href="#components">Components</a>
            <a href="#workflow">How it works</a>
            <a href="#composer">Composer</a>
            <a href="#customize">Customize</a>
            <button onClick={() => open("Docs")}>Docs</button>
            <button onClick={() => open("Contribute")}>
              Contribute <ArrowUpRight />
            </button>
          </nav>
          <label className="search">
            <Search />
            <input
              ref={search}
              placeholder="Search components..."
              aria-label="Search components"
              value={query}
              onChange={(e) => {
                setQuery(e.target.value);
                setFilter("All");
                document.getElementById("components")?.scrollIntoView();
              }}
            />
            {query ? (
              <button aria-label="Clear search" onClick={() => setQuery("")}>
                <X />
              </button>
            ) : (
              <kbd>Ctrl K</kbd>
            )}
          </label>
          <button
            className="icon theme"
            aria-label="Toggle theme"
            onClick={() => {
              localStorage.theme = light ? "dark" : "light";
              setLight(!light);
            }}
          >
            {light ? <Moon /> : <Sun />}
          </button>
        </div>
      </header>
      <div className="wrap">
        <section className="hero">
          <div className="vista" aria-hidden="true">
            <div className="scenery">
              <span className="night-sky" />
              <span className="meadow">
                <i />
                <i />
                <i />
              </span>
              <span className="flock">
                <i />
                <i />
                <i />
              </span>
              <span className="smoke">
                <i />
                <i />
                <i />
              </span>
            </div>
          </div>
          <div className="eyebrow">OPEN SOURCE / GO + BUBBLE TEA</div>
          <h1>
            Build better
            <br />
            <em>terminal interfaces.</em>
          </h1>
          <p>
            Copy ready-to-use components into your Go project. <br />
            Customize every detail. Keep the source.
          </p>
          <div className="flex gap-3">
            <a className="primary" href="#components">
              Browse components <ArrowRight />
            </a>
            <button className="secondary" onClick={() => open("Downloads")}>
              <Download /> Download
            </button>
          </div>
        </section>
        <div className="trail">
          <section id="components">
            <div className="toolbar">
              <h2>
                Components <sup>{String(shown.length).padStart(2, "0")}</sup>
              </h2>
              <div className="filters">
                {["All", ...new Set(items.map((i) => i.category))].map((f) => (
                  <button
                    key={f}
                    aria-pressed={filter === f}
                    onClick={() => setFilter(f)}
                  >
                    {f}
                  </button>
                ))}
              </div>
              <div className="views">
                <button
                  aria-label="Grid view"
                  aria-pressed={!list}
                  onClick={() => setList(false)}
                >
                  <LayoutGrid />
                </button>
                <button
                  aria-label="List view"
                  aria-pressed={list}
                  onClick={() => setList(true)}
                >
                  <List />
                </button>
              </div>
            </div>
            <div className={list ? "cards rows" : "cards"}>
              {shown.map((i) => (
                <article key={i.slug} data-kind={i.slug}>
                  <button className="card" onClick={() => open(i)}>
                    <Preview item={i} />
                    <div className="caption">
                      <h3>{i.name}</h3>
                      <p>{i.description}</p>
                    </div>
                  </button>
                  <Clipboard value={i.source} />
                </article>
              ))}
              {!shown.length && (
                <div className="col-span-full py-10">
                  No matching components.{" "}
                  <button
                    onClick={() => {
                      setQuery("");
                      setFilter("All");
                    }}
                  >
                    Clear filters
                  </button>
                </div>
              )}
              {filter === "All" && !query && <Sketch />}
              {filter === "All" && !query && (
                <button className="invite" onClick={() => open("Contribute")}>
                  <Users />
                  <h3>Contribute a component</h3>Read the guidelines{" "}
                  <ArrowUpRight />
                </button>
              )}
            </div>
          </section>
          <Walkthrough />
          <Composer />
          <Personalize download={() => open("Downloads")} />
          <footer>
            <span>TermKit · MIT</span>
            <div className="resource-links">
              <button onClick={() => open("Downloads")}>Download</button>
              <a href={repo}>GitHub</a>
              <a href={repo + "/issues/new/choose"}>Report an issue</a>
            </div>
          </footer>
        </div>
      </div>
      <dialog
        ref={modal}
        onClose={() => setActive(null)}
        onClick={(e) => {
          if (e.target === modal.current) modal.current.close();
        }}
      >
        <div className="inside">
          <button
            aria-label="Close"
            className="icon close"
            onClick={() => modal.current?.close()}
          >
            <X />
          </button>
          {active === "Downloads" ? (
            <Downloads />
          ) : active === "Docs" ? (
            <>
              <h2>Use a component</h2>
              <p>
                Open Source and copy the Go code into the path shown on the
                component. You can use it without installing TermKit.
              </p>
              <pre>
                {
                  "go get charm.land/bubbletea/v2@v2.4.1 charm.land/lipgloss/v2@v2.1.1"
                }
              </pre>
              <p>
                Import the component under your Go module path. For example, if
                your module is example.com/demo
              </p>
              <pre>
                {'import "example.com/demo/ui/spinner"\n\ns := spinner.New()'}
              </pre>
              <p>
                Use the model in your Bubble Tea application. The parent handles
                focus and quit keys.
              </p>
              <h3>Customize in your terminal</h3>
              <p>
                <button className="secondary" onClick={() => open("Downloads")}>
                  <Download />
                  Download TermKit
                </button>
              </p>
              <p>
                In your project, run <code>termkit</code> to browse or open an
                editor directly. Ctrl+S exports your customized source.
              </p>
              <pre>termkit customize spinner</pre>
              <p>
                Sync new source components from this site. Review downloaded
                code before running it.
              </p>
              <pre>
                termkit sync{" "}
                {typeof window === "undefined" ? "" : window.location.origin}
                /registry/v1/index.json{"\n"}termkit list --remote
              </pre>
              <a className="secondary" href="/registry/v1/index.json">
                Registry index
              </a>
              <button className="primary" onClick={() => open(items[0])}>
                Try the spinner <ArrowRight />
              </button>
            </>
          ) : active === "Contribute" ? (
            <>
              <h2>Contribute a component</h2>
              <Stack />
              <p>
                Fork TermKit and open the community folder in your checkout.
                Create a starter component, then edit component.json and
                component.go to make it yours.
              </p>
              <p>
                Include a reusable component.go and a behavior test. Review the
                code and run npm run previews to capture its initial Go view.
                Check keyboard controls and narrow terminals. Use only code you
                have permission to share.
              </p>
              <pre>
                {
                  "termkit create my-widget\ntermkit validate my-widget\ntermkit audit my-widget"
                }
              </pre>
              <p>
                Open a pull request with a short demo and test results.
                Maintainers review submissions before publication.
              </p>
              <div className="resource-links">
                <a href={repo + "/blob/main/CONTRIBUTING.md"}>
                  Contributor guide <ArrowUpRight />
                </a>
                <a href={repo + "/issues/new/choose"}>Suggest a component</a>
                <a href={repo + "/compare"}>Open a pull request</a>
              </div>
            </>
          ) : (
            active && (
              <>
                <h2>{active.name}</h2>
                <p>
                  By {active.author} · v{active.version} · Go / Bubble Tea
                </p>
                {source && (
                  <>
                    <p>
                      Save the copied source as{" "}
                      <code>ui/{active.slug}/component.go</code>. Import it as{" "}
                      <code>{active.packageName}</code> and call{" "}
                      <code>
                        {active.packageName}
                        .New()
                      </code>
                      .
                    </p>
                  </>
                )}
                <div className="filters mb-4">
                  <button
                    aria-pressed={!source}
                    onClick={() => setSource(false)}
                  >
                    Preview
                  </button>
                  <button aria-pressed={source} onClick={() => setSource(true)}>
                    <CodeXml /> Source
                  </button>
                </div>
                {source ? (
                  <>
                    <div className="relative">
                      <Clipboard value={active.source} />
                      <pre>{active.source}</pre>
                    </div>
                    {active.bundled ? (
                      <>
                        <p>Optional terminal editor</p>
                        <pre>termkit customize {active.slug}</pre>
                      </>
                    ) : (
                      <>
                        <p>Install from the synced registry</p>
                        <pre>termkit add {active.slug}</pre>
                      </>
                    )}
                    <button className="secondary" onClick={() => open("Docs")}>
                      Setup guide
                    </button>
                  </>
                ) : (
                  <>
                    <Preview key={reset} item={active} live />
                    <p>
                      {[
                        "spinner",
                        "progress",
                        "input",
                        "confirm",
                        "status",
                        "select",
                      ].includes(active.slug)
                        ? "Browser demo · " + active.keys
                        : "Captured Go output · " + active.keys}
                    </p>
                    <div className="flex gap-3">
                      <button
                        className="primary"
                        onClick={() => setSource(true)}
                      >
                        View source <ArrowRight />
                      </button>
                      <button
                        className="secondary"
                        onClick={() => setReset(reset + 1)}
                      >
                        <RotateCcw /> Reset
                      </button>
                    </div>
                  </>
                )}
              </>
            )
          )}
        </div>
      </dialog>
    </main>
  );
}

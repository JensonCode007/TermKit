"use client";
import Stack from "./stack";
import { useEffect, useRef, useState } from "react";
import {
  ArrowUpRight,
  BookOpen,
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
function Preview({ slug, live = false }: { slug: string; live?: boolean }) {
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
    const id = setInterval(() => setFrame((f) => (f + 1) % 10), 90);
    return () => clearInterval(id);
  }, [slug]);
  const n = Math.floor((progress * 24) / 100);
  return (
    <div
      className="stage"
      tabIndex={live ? 0 : undefined}
      autoFocus={live}
      onKeyDown={(e) => {
        if (!live) return;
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
      <span className="lights" aria-hidden>
        ● ● ●
      </span>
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
        <span>Run the Go example locally</span>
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
  const [light, setLight] = useState(false);
  const [active, setActive] = useState<Item | "Docs" | "Contribute" | null>(
    null,
  );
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
      modal.current?.querySelector<HTMLElement>(".stage")?.focus();
    }
  }, [active, source, reset]);
  useEffect(() => {
    setLight(localStorage.theme === "light");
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
    <main className={light ? "light" : ""}>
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
          <Stack />
          <div className="eyebrow">OPEN SOURCE</div>
          <h1>
            Build better
            <br />
            <em>terminal interfaces.</em>
          </h1>
          <p>
            Add Bubble Tea components to your Go project.
            <br />
            You own the source. No TermKit runtime required.
          </p>
          <div className="flex gap-3">
            <a className="primary" href="#components">
              Browse components <ArrowRight />
            </a>
            <button className="secondary" onClick={() => open("Docs")}>
              <BookOpen /> Get started
            </button>
          </div>
        </section>
        <section id="components">
          <div className="toolbar">
            <h2>
              Components <sup>{String(items.length).padStart(2, "0")}</sup>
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
              <article key={i.slug}>
                <button className="card" onClick={() => open(i)}>
                  <Preview slug={i.slug} />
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
            {filter === "All" && !query && (
              <button className="invite" onClick={() => open("Contribute")}>
                <Users />
                <h3>Contribute a component</h3>Read the guidelines{" "}
                <ArrowUpRight />
              </button>
            )}
          </div>
        </section>
        <footer>
          TermKit v0.1.0{" "}
          <span>Simulated previews · Open a component to try it</span>
        </footer>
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
          {active === "Docs" ? (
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
                From a TermKit checkout, use Go 1.27.5 to install the CLI. Make
                sure your Go bin directory is on PATH. On Windows you can also
                run the included install.ps1 script.
              </p>
              <pre>go install ./cmd/termkit</pre>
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
              <p>
                Start from community/confirm in a fork of TermKit. Give your
                folder a unique lowercase name, then update component.json with
                your name, version, description, controls and author credit.
              </p>
              <p>
                Include a reusable component.go, a behavior test and a browser
                simulation in app/gallery.tsx. Check keyboard controls and
                narrow terminals. Use only code you have permission to share.
              </p>
              <pre>{"go test ./...\nnpm run build"}</pre>
              <p>
                Open a pull request with a short demo and test results.
                Maintainers review submissions before publication. Public
                submissions open when the repository launches.
              </p>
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
                      <code>
                        {active.slug === "select" ? "selectmenu" : active.slug}
                      </code>{" "}
                      and call{" "}
                      <code>
                        {active.slug === "select" ? "selectmenu" : active.slug}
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
                    <Preview key={reset} slug={active.slug} live />
                    <p>Simulated preview · {active.keys}</p>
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

import { useState } from "react";
export default function Stack() {
  const [open, setOpen] = useState(false);
  return (
    <button
      type="button"
      className="stack"
      onPointerEnter={(e) => {
        if (e.pointerType === "mouse") e.currentTarget.classList.add("hovered");
      }}
      onPointerLeave={(e) => e.currentTarget.classList.remove("hovered")}
      aria-expanded={open}
      aria-label="How TermKit works"
      onClick={() => setOpen(!open)}
      onKeyDown={(e) => {
        if (e.key === "Escape") {
          setOpen(false);
          e.currentTarget.blur();
        }
      }}
    >
      <svg
        aria-hidden="true"
        xmlns="http://www.w3.org/2000/svg"
        viewBox="0 0 520 310"
        fill="none"
      >
        <defs>
          <pattern
            id="grid"
            width="80"
            height="40"
            patternUnits="userSpaceOnUse"
          >
            <path
              d="M0 0L80 40M0 40L80 0"
              stroke="#60ecaa"
              strokeOpacity=".22"
              strokeWidth=".7"
            />
          </pattern>
          <pattern id="dots" width="4" height="4" patternUnits="userSpaceOnUse">
            <circle cx="2" cy="2" r=".65" fill="#81ffc2" opacity=".68" />
          </pattern>
          <linearGradient id="edge">
            <stop stop-color="#20563d" />
            <stop offset=".5" stop-color="#39865b" />
            <stop offset=".501" stop-color="#163e2d" />
            <stop offset="1" stop-color="#0a2219" />
          </linearGradient>
          <linearGradient id="top" x2=".6" y2="1">
            <stop stop-color="#194d35" />
            <stop offset="1" stop-color="#0b1c16" />
          </linearGradient>
          <radialGradient id="fade">
            <stop offset=".28" stop-color="white" />
            <stop offset="1" />
          </radialGradient>
          <mask id="mask">
            <ellipse cx="260" cy="155" rx="260" ry="155" fill="url(#fade)" />
          </mask>
          <filter id="glow" x="-80%" y="-80%" width="260%" height="260%">
            <feGaussianBlur stdDeviation="8" />
          </filter>
          <path
            id="plate"
            d="M137 99Q131 96 137 93L252 35Q260 31 268 35L383 93Q389 96 383 99L268 157Q260 161 252 157Z"
          />
          <g id="layer" stroke="#78f5b0" strokeLinejoin="round">
            <path
              id="side"
              d="M134 96V112Q134 114 138 116L252 174Q260 178 268 174L382 116Q386 114 386 112V96"
              fill="url(#edge)"
            />
            <use href="#side" fill="url(#dots)" />
            <use href="#plate" fill="url(#top)" />
            <use href="#plate" fill="url(#dots)" opacity=".45" />
            <path d="M260 160v16" strokeWidth="2.6" />
          </g>
          <path
            id="plus"
            d="M-5 0H5M0-5V5"
            stroke="#72eea9"
            strokeWidth="1.5"
          />
        </defs>
        <g mask="url(#mask)">
          <path fill="url(#grid)" d="M0 0H520V310H0z" />
        </g>
        <g className="blocks">
          <g className="base">
            <use href="#layer" y="104" opacity=".85" />
          </g>
          <use href="#layer" y="52" />
          <g className="lid">
            <use
              href="#plate"
              y="27"
              stroke="#36ff8c"
              strokeWidth="7"
              filter="url(#glow)"
              opacity=".65"
            />
            <use href="#layer" />
            <path
              id="prompt"
              d="M209 89H253V111M264 117L301 98"
              stroke="#91ffc2"
              strokeWidth="11"
              transform="translate(-4 -5)"
            />
            <use href="#prompt" filter="url(#glow)" />
          </g>
        </g>
        <g className="markers">
          <use href="#plus" x="80" y="110" />
          <use href="#plus" x="440" y="210" />
          <use href="#plus" x="380" y="40" />
          <use href="#plus" x="140" y="260" />
        </g>
      </svg>
      <span className="stack-notes">
        <span>
          <strong>Contributors</strong>Build and share TUIs
        </span>
        <span>
          <strong>TermKit</strong>Packages Go source
        </span>
        <span>
          <strong>Your project</strong>Edit and run locally
        </span>
      </span>
    </button>
  );
}

import { Analytics } from "@vercel/analytics/next";
import "@fontsource-variable/dm-sans/index.css";
import "@fontsource/jersey-10/latin.css";
import "@fontsource-variable/geist-mono/index.css";
import "./style.css";
import "./valley.css";
import "./studio.css";
import "./trail.css";

export const metadata = {
  title: "TermKit | Terminal UI components",
  description: "Explore editable Go components, compose Bubble Tea layouts and personalize your terminal with TermKit.",
};
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        {children}
        <Analytics />
      </body>
    </html>
  );
}

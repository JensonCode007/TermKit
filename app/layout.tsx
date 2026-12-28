import "@fontsource-variable/dm-sans/index.css";
import "@fontsource/jersey-10/latin.css";
import "@fontsource-variable/geist-mono/index.css";
import "./style.css";
import "./valley.css";
import "./studio.css";
import "./trail.css";

export const metadata = {
  title: "TermKit | Terminal UI components",
  description: "Explore and copy open-source Go components for Bubble Tea.",
};
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}

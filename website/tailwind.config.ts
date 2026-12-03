import type { Config } from "tailwindcss";

export default {
  content: ["./app/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}", "./lib/**/*.{ts,tsx}"],
  theme: {
    spacing: {
      px: "1px",
      0: "0px",
      0.5: "2px",
      1: "4px",
      2: "8px",
      3: "12px",
      4: "16px",
      6: "24px",
      8: "32px",
      10: "40px",
      12: "48px",
      16: "64px",
      20: "80px",
      24: "96px",
    },
    extend: {
      colors: {
        surface: {
          base: "#000000",
          one: "#181818",
          two: "#1F1F1F",
          three: "#272727",
          four: "#313131",
          warm: "#131209",
        },
        ink: {
          DEFAULT: "#FFFFFF",
          soft: "#9B9B9B",
        },
        human: "#4ADE80",
        automatic: "#FBBF24",
      },
      fontFamily: {
        sans: ["var(--font-geist-sans)", "ui-sans-serif", "system-ui", "sans-serif"],
        mono: ["var(--font-geist-mono)", "ui-monospace", "monospace"],
      },
      transitionTimingFunction: {
        base: "cubic-bezier(0.22, 1, 0.36, 1)",
      },
      maxWidth: {
        copy: "680px",
      },
    },
  },
  plugins: [],
} satisfies Config;

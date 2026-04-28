import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{js,ts,jsx,tsx,mdx}",
    "./components/**/*.{js,ts,jsx,tsx,mdx}",
  ],
  theme: {
    extend: {
      colors: {
        ink: "#18230f",
        moss: "#5c7457",
        paper: "#f7f5ef",
        sand: "#ded6c8",
        ember: "#c9704a",
      },
    },
  },
  plugins: [],
};

export default config;


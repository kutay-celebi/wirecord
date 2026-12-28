import { defineConfig } from "astro/config";
import starlight from "@astrojs/starlight";

export default defineConfig({
  site: "https://kutay-celebi.github.io",
  base: "/wirecord",
  integrations: [
    starlight({
      title: "wirecord",
      logo: { light: "./src/assets/icon.svg", dark: "./src/assets/icon-dark.svg", alt: "" },
      locales: {
        root: { label: "Türkçe", lang: "tr" },
        en: { label: "English" },
      },
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/kutay-celebi/wirecord" }],
      sidebar: ["setup", "discord-ban", "troubleshooting", "details"],
      customCss: ["./src/styles/custom.css"],
    }),
  ],
});

import { getCollection } from "astro:content";
import { text } from "./landing/text";

const root = import.meta.env.BASE_URL.replace(/\/$/, "");
const absolute = (path: string) => new URL(`${root}/${path}`, import.meta.env.SITE).href;
const order = ["setup", "discord-ban", "troubleshooting", "details"];

async function pages(lang: keyof typeof text) {
  const prefix = lang === "tr" ? "" : `${lang}/`;
  const docs = await getCollection("docs");
  return docs
    .filter((doc) => doc.id.startsWith("en/") === (lang === "en"))
    .map((doc) => ({ ...doc, url: absolute(`${doc.id}/`), rank: order.indexOf(doc.id.slice(prefix.length)) }))
    .sort((a, b) => a.rank - b.rank);
}

export async function index() {
  const section = async (lang: keyof typeof text, name: string) =>
    [`## ${name}`, "", ...(await pages(lang)).map((p) => `- [${p.data.title}](${p.url}): ${p.data.description}`)].join("\n");
  return [
    "# wirecord",
    `> ${text.en.description}`,
    `Source code and downloads: https://github.com/kutay-celebi/wirecord\n\nAll pages in one file: ${absolute("llms-full.txt")}`,
    await section("en", "English"),
    await section("tr", "Türkçe"),
  ].join("\n\n") + "\n";
}

export async function full() {
  const all = [...(await pages("en")), ...(await pages("tr"))];
  return all
    .map((p) => {
      const body = p.body!.replace(/\]\((\.\.\/[^)]*)\)/g, (_, link) => `](${new URL(link, p.url).href})`);
      return `# ${p.data.title}\n\nURL: ${p.url}\n\n${body.trim()}\n`;
    })
    .join("\n---\n\n");
}

import { defineConfig, markdown, openapi } from "sourcey";

export default defineConfig({
  name: "Hedgehog Tracker",
  siteUrl: "https://hedgehog-pm.github.io",
  baseUrl: "/service-tracker",
  prettyUrls: "slash",
  tryIt: false,
  codeSamples: ["curl", "go", "typescript"],
  navigation: {
    tabs: [
      {
        tab: "Руководство",
        id: "guides",
        slug: "",
        source: markdown({
          groups: [
            { group: "Начать работу", pages: ["index", "concepts", "quick-start"] },
            { group: "Руководства", pages: ["guides/tasks", "guides/boards"] },
            { group: "Справка", pages: ["limitations", "faq"] },
          ],
        }),
      },
      { tab: "API", id: "api", slug: "api", source: openapi("./openapi.yaml") },
    ],
  },
});

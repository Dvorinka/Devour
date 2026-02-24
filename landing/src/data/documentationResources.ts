export type DocumentationResource = {
  name: string
  description: string
  url: string
}

export const documentationResources: DocumentationResource[] = [
  {
    name: "Astro",
    description: "A great static site generator.",
    url: "https://astro.build/",
  },
  {
    name: "Starlight",
    description:
      "A module for Astro that provides a starting point for building documentation websites.",
    url: "https://starlight.astro.build/",
  },
  {
    name: "HiDeoo/starlight-theme-rapide",
    description: "A theme for Starlight.",
    url: "https://github.com/HiDeoo/starlight-theme-rapide",
  },
]

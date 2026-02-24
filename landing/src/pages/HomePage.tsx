import { Hero } from "@/components/sections/Hero"
import { Features } from "@/components/sections/Features"
import { CodeShowcase } from "@/components/sections/CodeShowcase"
import { Architecture } from "@/components/sections/Architecture"
import { Languages } from "@/components/sections/Languages"
import { DocumentationPreview } from "@/components/sections/DocumentationPreview"
import { QuickStart } from "@/components/sections/QuickStart"
import { Footer } from "@/components/sections/Footer"

export function HomePage() {
  return (
    <div className="relative z-10">
      <main>
        <Hero />
        <Features />
        <CodeShowcase />
        <Architecture />
        <Languages />
        <DocumentationPreview />
        <QuickStart />
      </main>
      <Footer />
    </div>
  )
}

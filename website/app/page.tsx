import { Nav } from "@/components/Nav";
import { Hero } from "@/components/Hero";
import { TaglineReveal } from "@/components/TaglineReveal";
import { Benefits } from "@/components/Benefits";
import { HowItWorks } from "@/components/HowItWorks";
import { Faq } from "@/components/Faq";

export default function Home() {
  return (
    <>
      <Nav />
      <main id="main">
        <Hero />
        <TaglineReveal />
        <Benefits />
        <HowItWorks />
        <Faq />
      </main>
    </>
  );
}

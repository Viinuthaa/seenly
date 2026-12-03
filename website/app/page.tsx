import { Nav } from "@/components/Nav";
import { Hero } from "@/components/Hero";
import { TaglineReveal } from "@/components/TaglineReveal";
import { Benefits } from "@/components/Benefits";

export default function Home() {
  return (
    <>
      <Nav />
      <main id="main">
        <Hero />
        <TaglineReveal />
        <Benefits />
      </main>
    </>
  );
}

import { site } from "@/lib/site";

export default function Home() {
  return (
    <main id="main" className="flex min-h-screen items-center justify-center px-4">
      <h1 className="heading-1 heading-gradient">{site.name}</h1>
    </main>
  );
}

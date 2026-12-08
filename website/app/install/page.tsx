import type { Metadata } from "next";
import { DownloadSimple } from "@phosphor-icons/react/dist/ssr";
import { LegalPage, LegalSection } from "@/components/LegalPage";
import { site } from "@/lib/site";

export const metadata: Metadata = {
  title: "Install Seenly | Seenly",
  description: "Install the Seenly Chrome extension from GitHub in about a minute. No store account needed.",
  alternates: { canonical: "/install" },
};

const linkClass = "text-ink underline underline-offset-4";

export default function Install() {
  return (
    <LegalPage title="Install Seenly">
      <LegalSection heading="Before you start">
        <p>You need Chrome on a desktop computer and a Gmail account. Installing takes about a minute.</p>
      </LegalSection>

      <LegalSection heading="1. Download the extension">
        <p>Download seenly.zip and unzip it so you have a folder of files.</p>
        <a
          href={`${site.repoUrl}/releases/latest/download/seenly.zip`}
          className="button-md inline-flex w-fit items-center gap-2 rounded-lg bg-ink px-3 py-2 text-surface-base transition-[transform,background-color] duration-300 ease-base hover:bg-[#e6e6e6] active:scale-[0.98]"
        >
          <DownloadSimple className="size-6" weight="bold" aria-hidden="true" />
          Download seenly.zip
        </a>
        <p>
          Prefer to look first? Open the{" "}
          <a href={`${site.repoUrl}/releases/latest`} className={linkClass}>
            latest release on GitHub
          </a>
          .
        </p>
      </LegalSection>

      <LegalSection heading="2. Turn on developer mode">
        <p>
          In Chrome, type chrome://extensions into the address bar and press Enter. Switch on Developer mode in the top
          right corner.
        </p>
      </LegalSection>

      <LegalSection heading="3. Load the folder">
        <p>
          Choose Load unpacked and select the folder you unzipped. Seenly appears in your list of extensions. Pin it to
          the toolbar so it is easy to reach.
        </p>
      </LegalSection>

      <LegalSection heading="4. Sign in and start tracking">
        <p>
          Click the Seenly icon and sign in with Google. Then open Gmail, write a message and turn on Track email beside
          Send.
        </p>
      </LegalSection>

      <LegalSection heading="Good to know">
        <p>
          Chrome may remind you at startup that a developer mode extension is on. That is normal for an extension
          installed this way.
        </p>
        <p>
          While Seenly is in testing, only Google accounts that have been added as testers can sign in. To be added,
          write to {site.contactEmail} with the Gmail address you use.
        </p>
        <p>To update, download the newest release, replace the folder, and press the reload arrow on the Seenly card.</p>
      </LegalSection>
    </LegalPage>
  );
}

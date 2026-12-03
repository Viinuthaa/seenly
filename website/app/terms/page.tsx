import type { Metadata } from "next";
import { LegalPage, LegalSection } from "@/components/LegalPage";
import { site } from "@/lib/site";

export const metadata: Metadata = {
  title: "Terms | Seenly",
  description: "The terms for using the Seenly Chrome extension and website.",
  alternates: { canonical: "/terms" },
};

export default function Terms() {
  return (
    <LegalPage title="Terms" updated="December 2026">
      <LegalSection heading="Using Seenly">
        <p>
          Seenly is a free Chrome extension and web service that records when emails you choose to track are opened. By
          using it you agree to these terms.
        </p>
      </LegalSection>

      <LegalSection heading="What you are responsible for">
        <p>
          You are responsible for the emails you track and for following the laws that apply to you and your recipients,
          including any duty to tell recipients that opens are recorded.
        </p>
        <p>
          Do not use Seenly to harass anyone, to collect information about people who have asked you to stop contacting
          them, or to break the law.
        </p>
      </LegalSection>

      <LegalSection heading="Accuracy of results">
        <p>
          Open tracking is not exact. Mail clients, security scanners and privacy features can load or block images
          without a person reading the message. Seenly rates each open, and the rating is an estimate.
        </p>
      </LegalSection>

      <LegalSection heading="The service">
        <p>
          Seenly is provided as it is, with no promise that it will always be available or free of errors. Features can
          change, and the service can be paused or ended. Where the law allows, Seenly is not liable for losses that
          come from using it or from being unable to use it.
        </p>
      </LegalSection>

      <LegalSection heading="Ending your use">
        <p>
          You can stop at any time by removing the extension. Access can be removed for anyone who breaks these terms.
        </p>
      </LegalSection>

      <LegalSection heading="Contact">
        <p>Questions about these terms can be sent to {site.contactEmail}.</p>
      </LegalSection>
    </LegalPage>
  );
}

import type { Metadata } from "next";
import { LegalPage, LegalSection } from "@/components/LegalPage";
import { site } from "@/lib/site";

export const metadata: Metadata = {
  title: "Privacy policy | Seenly",
  description: "What Seenly collects when you track an email, how long it is kept, and how to remove it.",
  alternates: { canonical: "/privacy" },
};

export default function Privacy() {
  return (
    <LegalPage title="Privacy policy" updated="December 2026">
      <LegalSection heading="What this covers">
        <p>
          This policy explains what Seenly collects when you use the Seenly Chrome extension and website, and what
          happens to the people you send tracked emails to.
        </p>
      </LegalSection>

      <LegalSection heading="What Seenly collects from you">
        <p>
          When you sign in with Google, Seenly receives your Google account ID and email address. It uses them to keep
          your tracked emails separate from everyone else&rsquo;s.
        </p>
        <p>
          For each email you choose to track, Seenly stores the recipient address, the subject line and the time it was
          sent.
        </p>
      </LegalSection>

      <LegalSection heading="What Seenly collects when an email is opened">
        <p>
          When a recipient&rsquo;s mail client loads the tracking image, Seenly stores the time of the open, how many
          seconds after sending it happened, the mail client signature (the user agent) and the rating Seenly gives the
          open. The IP address is never stored as it is. It is saved only as a shortened, keyed hash.
        </p>
        <p>
          Tracking tokens in the image address are also saved only as keyed hashes, so a copy of the database cannot be
          used to rebuild a tracking link.
        </p>
      </LegalSection>

      <LegalSection heading="What Seenly does not collect">
        <p>
          Seenly does not store message bodies, attachments, your inbox, your contacts or your Gmail history. It does
          not sell data and does not use it for advertising.
        </p>
      </LegalSection>

      <LegalSection heading="How long data is kept">
        <p>
          Tracked emails and their opens are deleted automatically after 90 days. Removing the extension stops tracking
          of new emails.
        </p>
      </LegalSection>

      <LegalSection heading="Your recipients">
        <p>
          Recipients are not notified that an email is tracked. Seenly adds one invisible image to the message. Some
          mail clients let readers block images, and opens are then not recorded.
        </p>
        <p>
          Laws about tracking vary by country. You are responsible for telling recipients about tracking when the law
          where you or they live requires it.
        </p>
      </LegalSection>

      <LegalSection heading="Service providers">
        <p>
          Seenly runs on third party hosting and database providers. They process data only to run the service.
        </p>
      </LegalSection>

      <LegalSection heading="Asking for your data to be removed">
        <p>
          To have your data deleted before the 90 day limit, write to {site.contactEmail} from the email address you
          signed in with.
        </p>
      </LegalSection>

      <LegalSection heading="Changes">
        <p>
          If this policy changes in a way that affects what is collected, the date at the top of this page changes with
          it.
        </p>
      </LegalSection>
    </LegalPage>
  );
}

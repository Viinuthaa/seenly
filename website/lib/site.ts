export const site = {
  name: "Seenly",
  title: "Seenly: Gmail email open tracker for Chrome",
  description:
    "Seenly shows when your Gmail messages are opened and rates each open as likely human or automatic. Free Chrome extension, no message bodies stored.",
  url: process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000",
  chromeStoreUrl: process.env.NEXT_PUBLIC_CHROME_STORE_URL ?? "",
  repoUrl: "https://github.com/Viinuthaa/seenly",
  contactEmail: process.env.NEXT_PUBLIC_CONTACT_EMAIL ?? "{{contact_email}}",
};

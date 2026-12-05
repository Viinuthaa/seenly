import { apiUrl } from "./config";
import { send, type CreatedEmail } from "./messages";
import { start } from "./scan";
import { installSendInterceptor } from "./send";

document.documentElement.dataset.seenlyReady = "1";
start(document);
installSendInterceptor(document, {
  apiUrl,
  createEmail: (recipient, subject) => send<CreatedEmail>({ type: "email:create", recipient, subject }),
});

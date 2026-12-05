import { send } from "./messages";
import { mountPopup } from "./popup-view";

const root = document.getElementById("app");
if (root) mountPopup(root, send);

export const pixelAttribute = "data-seenly-pixel";

export function isSeenlyPixel(img: HTMLImageElement, apiUrl: string): boolean {
  return img.hasAttribute(pixelAttribute) || img.src.startsWith(`${apiUrl}/t/`);
}

export function removePixels(body: HTMLElement, apiUrl: string): void {
  body.querySelectorAll("img").forEach((img) => {
    if (isSeenlyPixel(img, apiUrl)) img.remove();
  });
}

export function insertPixel(body: HTMLElement, pixelUrl: string, apiUrl: string): void {
  removePixels(body, apiUrl);
  const img = body.ownerDocument.createElement("img");
  img.src = pixelUrl;
  img.alt = "";
  img.width = 1;
  img.height = 1;
  img.setAttribute("style", "border:0;width:1px;height:1px;opacity:0");
  img.setAttribute(pixelAttribute, "1");
  body.appendChild(img);
}

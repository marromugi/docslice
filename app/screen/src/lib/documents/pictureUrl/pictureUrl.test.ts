import { expect, it } from "vitest";
import { pageFileUrl } from "./pictureUrl";

it("names a picture in a page's folder by the document, the page and the file name, encoded", () => {
  expect(pageFileUrl(7, 2, "100% 図.png")).toBe("api/documents/7/pages/2/files/100%25%20%E5%9B%B3.png");
});

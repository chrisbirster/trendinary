import { render } from "@solidjs/web";
import { EditionReader } from "../../src/edition/EditionReader";
import { styles } from "../../src/styles.stylex";
import * as stylex from "@stylexjs/stylex";
import "../../src/reset.css";

const root = document.getElementById("root");
const data = document.getElementById("fixture")?.textContent;
if (!root || !data) throw new Error("Missing offline fixture");
const edition = JSON.parse(data);
render(() => (
  <main {...stylex.attrs(styles.page)}>
    <div {...stylex.attrs(styles.shell)}>
      <EditionReader edition={edition} />
    </div>
  </main>
), root);

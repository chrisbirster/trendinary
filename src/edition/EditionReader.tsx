import { createSignal, For, Show } from "solid-js";
import * as stylex from "@stylexjs/stylex";
import { styles } from "../styles.stylex";
import { checkedEdition, movement, type Card, type Edition } from "./projection";

const sx = stylex.attrs;
const labels = { current: "Current", quiet: "Verified quiet", degraded: "Coverage gap", stale: "Stale" };
const date = (ms: number) => new Date(ms).toISOString().slice(0, 16).replace("T", " ") + " UTC";

function EditionRow(props: { card: Card; digest: string; current: boolean }) {
  const card = () => props.card;
  const source = () => card().notes.find((note) => note.id === card().sourceID)!;
  const target = () => "evidence-" + props.digest + "-" + card().id;
  return (
    <article {...sx(styles.card)} data-topic={card().id}>
      <div {...sx(styles.cardKicker)}>#{card().rank} · {card().category}</div>
      <h2 {...sx(styles.cardTitle)}>
        <a href={"#" + target()}>{card().name}</a>
      </h2>
      <p {...sx(styles.cardCopy)} data-movement="">{movement(card(), props.current)}</p>
      <p data-reason="">{card().reason}</p>
      <details>
        <summary {...sx(styles.eyebrow)}>Source · {source().title}</summary>
        <div id={target()} tabindex={-1} data-source={source().id}>
          <h3 {...sx(styles.trendName)}>{source().title} · {date(source().observed)}</h3>
          <p>{source().summary}</p>
        </div>
        <p {...sx(styles.cardCopy)}>Evidence limit · {card().limit}</p>
      </details>
    </article>
  );
}

// Mounted only by the isolated fixture harness. Anchors stay inside the
// edition, including on refresh. No route, subscription, storage or API read.
export function EditionReader(props: { edition: Edition }) {
  const [query, setQuery] = createSignal("");
  const edition = () => checkedEdition(props.edition);
  const matches = () => {
    const needle = query().trim().toLowerCase();
    return (edition()?.cards ?? []).filter((card) =>
      (card.name + " " + card.category).toLowerCase().includes(needle));
  };

  return (
    <section aria-label="Fictional NOW chart" {...sx(styles.trendList)}>
      <div {...sx(styles.eyebrow)}>NOW · Fictional edition</div>
      <h1 {...sx(styles.whyTitle)}>What changed?</h1>
      <Show when={edition()} fallback={<p role="status">Unavailable · No verified edition to display.</p>}>
        {(view) => (
          <>
            <p role="status" {...sx(styles.cardCopy)}>{labels[view().state]} · {view().message}</p>
            <div {...sx(styles.statusSub)}>
              Evidence through {date(view().cutoff)} · {Math.floor((view().now - view().cutoff) / 60_000)} min ago in replay
              <br />Published {date(view().published)}
            </div>
            <Show when={view().cards.length > 0}>
              <label>
                Find a topic{" "}
                <input type="search" value={query()} maxlength={80}
                  style={{ width: "min(100%, 16rem)" }}
                  onInput={(event) => setQuery(event.currentTarget.value)} />
              </label>
              <span aria-live="polite" {...sx(styles.statusSub)}>
                {matches().length ? matches().length + " of " + view().cards.length + " topics" : "No matching topics. Clear search to see the chart."}
              </span>
              <details>
                <summary>How ranked</summary>
                <p {...sx(styles.cardCopy)}>This fictional chart keeps the supplied order. Change compares the last two complete hours. A gap or a missing or zero baseline leaves growth unknown.</p>
              </details>
              <For each={matches()}>
                {(card) => <EditionRow card={card} digest={view().digest} current={view().state === "current"} />}
              </For>
            </Show>
          </>
        )}
      </Show>
    </section>
  );
}

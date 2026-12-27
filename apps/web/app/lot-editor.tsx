"use client";
import { useEffect, useState } from "react";
import { api } from "../../../packages/api-client";
type Data = {
  id: string;
  title: string;
  description: string;
  room_id: string;
  category: string;
  condition: string;
  opening: number;
  increment: number;
  reserve: number;
  estimate_low: number;
  estimate_high: number;
  quantity: number;
  dimensions: string;
  weight: string;
  brand: string;
  handling: string;
  disassembly: boolean;
  image: string;
  images: string[];
};
export default function LotEditor({
  id,
  estateId,
  onSaved,
}: {
  id: string;
  estateId: string;
  onSaved: () => void;
}) {
  const [data, setData] = useState<Data | null>(null),
    [images, setImages] = useState<string[]>([]),
    [room, setRoom] = useState(""),
    [err, setErr] = useState(""),
    [busy, setBusy] = useState(false);
  useEffect(() => {
    api<Data>("/lots/" + id + "/edit-data")
      .then((d) => {
        setData(d);
        setImages(d.images.length ? d.images : d.image ? [d.image] : []);
      })
      .catch((e) => setErr(String(e)));
    fetch("/api/estates/" + estateId)
      .then((r) => r.json())
      .then((d) =>
        setRoom(d.lots.find((l: { id: string }) => l.id === id)?.room || ""),
      );
  }, [id, estateId]);
  async function upload(files: FileList | File[]) {
    setBusy(true);
    try {
      for (const file of Array.from(files)) {
        const f = new FormData();
        f.set("image", file);
        const r = await fetch("/api/estates/" + estateId + "/media", {
          method: "POST",
          body: f,
        });
        if (!r.ok) throw Error("Image upload failed");
        const v = await r.json();
        setImages((old) => [...old, v.url]);
      }
    } catch (e) {
      setErr(String(e));
    } finally {
      setBusy(false);
    }
  }
  if (!data) return <p role="status">{err || "Loading lot…"}</p>;
  return (
    <>
      <h2>Edit catalog lot</h2>
      {err && <p role="alert">{err}</p>}
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          setBusy(true);
          const v = (k: string) => String(f.get(k) || "");
          const cents = (k: string) => Math.round(Number(v(k)) * 100);
          void api("/lots/" + id + "/edit", {
            Title: v("title"),
            Description: v("description"),
            Room: v("room"),
            Category: v("category"),
            Condition: v("condition"),
            Opening: cents("opening"),
            Increment: cents("increment"),
            Reserve: cents("reserve"),
            EstimateLow: cents("low"),
            EstimateHigh: cents("high"),
            Quantity: Number(v("quantity")),
            Dimensions: v("dimensions"),
            Weight: v("weight"),
            Brand: v("brand"),
            Handling: v("handling"),
            Disassembly: f.has("disassembly"),
            Images: images,
          })
            .then(onSaved)
            .catch((e) => setErr(String(e)))
            .finally(() => setBusy(false));
        }}
      >
        {Object.entries({
          title: data.title,
          description: data.description,
          room,
          category: data.category,
          condition: data.condition,
          opening: data.opening / 100,
          increment: data.increment / 100,
          reserve: data.reserve / 100,
          low: data.estimate_low / 100,
          high: data.estimate_high / 100,
          quantity: data.quantity,
          dimensions: data.dimensions,
          weight: data.weight,
          brand: data.brand,
          handling: data.handling,
        }).map(([k, v]) => (
          <label key={k + String(k === "room" ? room : "")}>
            {k}
            <input
              name={k}
              defaultValue={v}
              required={[
                "title",
                "room",
                "opening",
                "increment",
                "quantity",
              ].includes(k)}
            />
          </label>
        ))}
        <label>
          <input
            name="disassembly"
            type="checkbox"
            defaultChecked={data.disassembly}
          />{" "}
          Disassembly required
        </label>
        <div
          className="dropZone"
          onDragOver={(e) => e.preventDefault()}
          onDrop={(e) => {
            e.preventDefault();
            void upload(e.dataTransfer.files);
          }}
        >
          Drop photographs here or select files
          <input
            aria-label="Upload photographs"
            type="file"
            accept="image/jpeg,image/png"
            multiple
            onChange={(e) => {
              if (e.target.files) void upload(e.target.files);
            }}
          />
        </div>
        {images.map((url, i) => (
          <div key={url} className="imageOrder">
            <img src={url} alt={"Lot photo " + (i + 1)} />
            <button
              type="button"
              className="secondary"
              disabled={i === 0}
              onClick={() =>
                setImages((old) => [url, ...old.filter((x) => x !== url)])
              }
            >
              {i === 0 ? "Cover" : "Make cover"}
            </button>
            <button
              type="button"
              className="secondary"
              disabled={i === 0}
              onClick={() =>
                setImages((old) => {
                  const next = [...old];
                  [next[i - 1], next[i]] = [next[i], next[i - 1]];
                  return next;
                })
              }
            >
              Move earlier
            </button>
            <button
              type="button"
              className="secondary"
              onClick={() => setImages((old) => old.filter((x) => x !== url))}
            >
              Remove
            </button>
          </div>
        ))}
        <button className="primary" disabled={busy}>
          Save changes
        </button>
      </form>
    </>
  );
}

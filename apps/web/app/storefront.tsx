"use client";
import { ArrowUpRight, Gavel, MapPin, Radio, Search } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import BidderRoom from "./bidder-room";
type Lot = {
  id: string;
  number: number;
  title: string;
  room: string;
  category: string;
  image: string;
  opening: number;
  condition: string;
  description: string;
};
type Sale = {
  estate: {
    id: string;
    title: string;
    description: string;
    city: string;
    state: string;
    cover_image?: string;
    contact_email?: string;
    pickup_instructions?: string;
    terms?: string;
    address?: string;
  };
  lots: Lot[];
};
export default function Storefront({
  slug,
  path,
}: {
  slug: string;
  path: string[];
}) {
  const [data, setData] = useState<Sale | null>(null),
    [q, setQ] = useState(""),
    [room, setRoom] = useState(
      path[0] === "rooms" ? decodeURIComponent(path[1] || "") : "All rooms",
    ),
    [error, setError] = useState(""),
    [live, setLive] = useState(path[0] === "live");
  useEffect(() => {
    fetch("/api/estates/" + encodeURIComponent(slug))
      .then((r) => {
        if (!r.ok) throw Error("Sale unavailable");
        return r.json();
      })
      .then(setData)
      .catch((e) => setError(String(e)));
  }, [slug]);
  const base = "/sale/" + slug;
  if (live && data)
    return (
      <BidderRoom estateId={data.estate.id} onBack={() => setLive(false)} />
    );
  const rooms = [...new Set(data?.lots.map((l) => l.room) || [])];
  const detail =
    path[0] === "lot"
      ? data?.lots.find((l) => String(l.number) === path[1])
      : undefined;
  return (
    <div className="storefront">
      <header className="storeHeader">
        <Link className="brand" href="/">
          <span className="brandmark">
            <Gavel size={21} />
          </span>
          LotNight
        </Link>
        <a href={base + "/catalog"}>Catalog</a>
        <button className="secondary" onClick={() => setLive(true)}>
          <Radio size={16} /> Auction room
        </button>
      </header>
      <main className="storeMain">
        {error && <p role="alert">{error}</p>}
        {data && (
          <>
            {detail ? (
              <>
                <img
                  className="storeDetail"
                  src={detail.image || "/estate.jpg"}
                  alt={detail.title}
                />
                <h1>{detail.title}</h1>
                <p>
                  Lot {detail.number} · {detail.room}
                </p>
                <p>{detail.description}</p>
                <p>Condition: {detail.condition}</p>
                <button className="primary" onClick={() => setLive(true)}>
                  Enter auction room
                </button>
              </>
            ) : (
              <>
                <section className="hero storeHero">
                  <div
                    className="heroImage"
                    style={
                      data.estate.cover_image
                        ? {
                            backgroundImage:
                              "linear-gradient(90deg,#191915 0%,rgba(25,25,21,.94) 22%,rgba(25,25,21,.55) 48%,rgba(25,25,21,.06) 100%),url(" +
                              JSON.stringify(data.estate.cover_image) +
                              ")",
                            backgroundSize: "cover",
                            backgroundPosition: "center",
                          }
                        : undefined
                    }
                  />
                  <div className="heroContent">
                    <span className="pill">{data.estate.state}</span>
                    <h2>{data.estate.title}</h2>
                    <div className="meta">
                      <span>
                        <MapPin size={16} />
                        {data.estate.city}
                      </span>
                    </div>
                    <p>{data.estate.description}</p>
                  </div>
                </section>
                {(data.estate.terms ||
                  data.estate.pickup_instructions ||
                  data.estate.address ||
                  data.estate.contact_email) && (
                  <section className="panel">
                    <h2>Sale information</h2>
                    {data.estate.terms && <p>Terms · {data.estate.terms}</p>}
                    {data.estate.pickup_instructions && (
                      <p>Pickup · {data.estate.pickup_instructions}</p>
                    )}
                    {data.estate.address && (
                      <p>Address · {data.estate.address}</p>
                    )}
                    {data.estate.contact_email && (
                      <p>Contact · {data.estate.contact_email}</p>
                    )}
                  </section>
                )}
                <div className="sectionTitle">
                  <h2>Estate catalog</h2>
                  <span>{data.lots.length} lots</span>
                </div>
                <div className="filters">
                  <label className="search">
                    <Search size={17} />
                    <input
                      placeholder="Search catalog"
                      value={q}
                      onChange={(e) => setQ(e.target.value)}
                    />
                  </label>
                  <select
                    aria-label="Room"
                    value={room}
                    onChange={(e) => setRoom(e.target.value)}
                  >
                    <option>All rooms</option>
                    {rooms.map((r) => (
                      <option key={r}>{r}</option>
                    ))}
                  </select>
                </div>
                <div className="lotGrid">
                  {data.lots
                    .filter(
                      (l) =>
                        (room === "All rooms" || l.room === room) &&
                        [l.title, l.room, l.category]
                          .join(" ")
                          .toLowerCase()
                          .includes(q.toLowerCase()),
                    )
                    .map((l) => (
                      <a
                        className="lotCard"
                        key={l.id}
                        href={base + "/lot/" + l.number}
                      >
                        <img src={l.image || "/interior.jpg"} alt="" />
                        <div>
                          <small>
                            Lot {l.number} · {l.room}
                          </small>
                          <h3>{l.title}</h3>
                          <span>
                            View lot <ArrowUpRight size={14} />
                          </span>
                        </div>
                      </a>
                    ))}
                </div>
              </>
            )}
          </>
        )}
      </main>
    </div>
  );
}

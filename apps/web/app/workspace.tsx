"use client";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { tableFeatures, useTable, type ColumnDef } from "@tanstack/react-table";
import {
  ArrowUpRight,
  Boxes,
  CalendarDays,
  ChartNoAxesCombined,
  Check,
  ChevronDown,
  ChevronRight,
  CircleDollarSign,
  Gavel,
  House,
  LayoutDashboard,
  LogIn,
  MapPin,
  Menu,
  Moon,
  PanelsTopLeft,
  Plus,
  Radio,
  ReceiptText,
  Search,
  Settings,
  Sun,
  Truck,
  X,
} from "lucide-react";
import { motion, useReducedMotion } from "motion/react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { api } from "../../../packages/api-client";
import { currencyFormatter } from "../../../packages/config";
import { Button } from "../../../packages/ui/button";
import { Dialog } from "../../../packages/ui/dialog";
import LotEditor from "./lot-editor";
import QRScanner from "./qr-scanner";
import RoomAnalytics from "./room-analytics";

type Estate = {
  id: string;
  slug: string;
  title: string;
  description: string;
  city: string;
  state: string;
  starts_at: string | null;
  currency: string;
  demo: boolean;
  terms?: string;
  approval_required?: boolean;
  cover_image?: string;
  contact_email?: string;
  pickup_instructions?: string;
};
type Lot = {
  id: string;
  number: number;
  title: string;
  description: string;
  room: string;
  category: string;
  condition: string;
  image: string;
  opening: number;
  increment: number;
  price: number;
  state: string;
  deadline: string | null;
  winner: string | null;
};
type Detail = { estate: Estate; lots: Lot[]; serverTime: string };
type User = {
  id: string;
  email: string;
  role: string;
  instanceAdmin?: boolean;
};
const formatMoney = currencyFormatter();
const money = (n: number) => formatMoney.format(n / 100);
const nav = [
  ["Overview", LayoutDashboard],
  ["Estates", House],
  ["Inventory", PanelsTopLeft],
  ["Live auction", Radio],
  ["Invoices", ReceiptText],
  ["Pickups", Truck],
  ["Reports", ChartNoAxesCombined],
] as const;
export default function Workspace({
  initialEstate,
  initialSection,
}: { initialEstate?: string; initialSection?: string } = {}) {
  const reducedMotion = useReducedMotion();
  const queryClient = useQueryClient();
  const [estates, setEstates] = useState<Estate[]>([]),
    [detail, setDetail] = useState<Detail | null>(null),
    [user, setUser] = useState<User | null>(null);
  const [selected, setSelected] = useState(initialEstate || ""),
    [section, setSection] = useState(initialSection || "Overview"),
    [room, setRoom] = useState("All rooms"),
    [search, setSearch] = useState(""),
    [modal, setModal] = useState(""),
    [error, setError] = useState(""),
    [mobile, setMobile] = useState(false),
    [light, setLight] = useState(false),
    [connected, setConnected] = useState(false),
    [now, setNow] = useState(0),
    [offset, setOffset] = useState(0),
    [lotId, setLotId] = useState(""),
    [tableView, setTableView] = useState(false);
  const refresh = useCallback(async () => {
    if (!selected) return;
    try {
      const d = await api<Detail>("/estates/" + selected);
      setDetail(d);
      void queryClient.invalidateQueries({ queryKey: ["catalog", selected] });
      setOffset(Date.parse(d.serverTime) - Date.now());
    } catch (e) {
      setError(String(e));
    }
  }, [selected, queryClient]);
  const init = useCallback(async () => {
    try {
      const [es, u] = await Promise.all([
        api<Estate[]>("/estates"),
        api<User | null>("/me"),
      ]);
      setEstates(es);
      setUser(u);
      setSelected((s) => s || es[0]?.id || "");
    } catch (e) {
      setError(String(e));
    }
  }, []);
  useEffect(() => {
    void init();
  }, [init]);
  useEffect(() => {
    const p = new URLSearchParams(location.search);
    if (p.get("view") === "inventory") {
      setSection("Inventory");
      setSearch(p.get("q") || "");
      setRoom(p.get("room") || "All rooms");
    }
    if (p.has("verify")) setModal("verify");
    else if (p.get("account") === "invoices") setModal("purchases");
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, []);
  useEffect(() => {
    if (!selected) return;
    let stopped = false;
    let ws: WebSocket;
    let retry: ReturnType<typeof setTimeout>;
    let sync: ReturnType<typeof setTimeout>;
    function connect() {
      if (stopped) return;
      ws = new WebSocket(
        (location.protocol === "https:" ? "wss:" : "ws:") +
          "//" +
          location.host +
          "/socket/" +
          selected,
      );
      ws.onmessage = () => {
        setConnected(true);
        clearTimeout(sync);
        sync = setTimeout(() => {
          void refresh();
        }, 100);
      };
      ws.onclose = () => {
        setConnected(false);
        if (!stopped) retry = setTimeout(connect, 2500);
      };
      ws.onerror = () => ws.close();
    }
    connect();
    return () => {
      stopped = true;
      clearTimeout(retry);
      clearTimeout(sync);
      ws?.close();
    };
  }, [selected, refresh, user]);
  const lots = detail?.lots || [],
    estate = detail?.estate,
    rooms = [...new Set(lots.map((l) => l.room))];
  const catalogParams = new URLSearchParams({
    q: search,
    room: room === "All rooms" ? "" : room,
    limit: "200",
  });
  const catalog = useQuery({
    queryKey: ["catalog", selected, search, room],
    queryFn: () =>
      api<{ items: Lot[]; total: number }>(
        "/estates/" + selected + "/catalog?" + catalogParams.toString(),
      ),
    enabled: !!selected && section === "Inventory",
  });
  const filtered = catalog.data?.items || [];
  useEffect(() => {
    if (section !== "Inventory") return;
    const url = new URL(location.href);
    url.searchParams.set("view", "inventory");
    if (search) url.searchParams.set("q", search);
    else url.searchParams.delete("q");
    if (room !== "All rooms") url.searchParams.set("room", room);
    else url.searchParams.delete("room");
    history.replaceState(null, "", url);
  }, [section, search, room]);

  const active = lots.find((l) => l.state === "OPEN" || l.state === "EXTENDED"),
    chosen = lots.find((l) => l.id === lotId) || active || lots[0];
  const chosenId = chosen?.id,
    chosenPrice = chosen?.price;
  const [activity, setActivity] = useState<{
    leading: boolean;
    events: { seq: number; price: number; created_at: string }[];
  } | null>(null);
  useEffect(() => {
    if (!chosenId || section !== "Live auction") return;
    let alive = true;
    api<typeof activity>("/lots/" + chosenId + "/activity")
      .then((v) => {
        if (alive) setActivity(v);
      })
      .catch(() => {
        if (alive) setActivity(null);
      });
    return () => {
      alive = false;
    };
  }, [chosenId, chosenPrice, section, user]);
  const run = async (fn: () => Promise<unknown>) => {
    try {
      setError("");
      await fn();
      setModal("");
      await init();
      await refresh();
    } catch (e) {
      setError(String(e));
    }
  };
  const go = (s: string) => {
    setSection(s);
    setMobile(false);
    setRoom("All rooms");
    setSearch("");
    if (s !== "Inventory") {
      const u = new URL(location.href);
      ["view", "q", "room"].forEach((k) => u.searchParams.delete(k));
      history.replaceState(null, "", u);
    }
  };
  const count = (state: string) => lots.filter((l) => l.state === state).length;
  return (
    <div className={"shell " + (light ? "light" : "")}>
      <aside className={mobile ? "sidebar show" : "sidebar"}>
        <div className="brand">
          <div className="brandmark">
            <Gavel size={23} />
          </div>
          <span>LotNight</span>
          <button
            className="mobileclose"
            onClick={() => setMobile(false)}
            aria-label="Close navigation"
          >
            <X />
          </button>
        </div>
        <div className="workspaceLabel">Workspace</div>
        <div className="switcher">
          <div className="switchIcon">
            <House size={18} />
          </div>
          <select
            aria-label="Select estate"
            value={selected}
            onChange={(e) => {
              setSelected(e.target.value);
              setDetail(null);
            }}
          >
            {estates.map((e) => (
              <option key={e.id} value={e.id}>
                {e.title}
              </option>
            ))}
          </select>
          <ChevronDown size={15} />
        </div>
        <div className="workspaceLabel navLabel">Estate management</div>
        <nav>
          {nav.map(([label, Icon]) => (
            <button
              key={label}
              className={"navItem " + (section === label ? "selected" : "")}
              onClick={() => go(label)}
            >
              <Icon size={19} />
              {label}
              {label === "Live auction" && active && <i className="dot" />}
            </button>
          ))}
        </nav>
        <div className="sideBottom">
          {user?.instanceAdmin && (
            <Link className="navItem" href="/admin">
              <Settings size={19} />
              Instance administration
            </Link>
          )}
          <button className="navItem" onClick={() => setModal("settings")}>
            <Settings size={19} />
            Settings
          </button>
          <button className="profile" onClick={() => setModal("account")}>
            <span className="avatar">{user ? "LO" : "LN"}</span>
            <span>
              <b>{user ? user.email.split("@")[0] : "Guest workspace"}</b>
              <small>{user?.role || "Public access"}</small>
            </span>
            <ChevronDown size={15} />
          </button>
        </div>
      </aside>
      <main>
        <header className="top">
          <button
            className="mobilemenu"
            onClick={() => setMobile(true)}
            aria-label="Open navigation"
          >
            <Menu />
          </button>
          <div className="crumb">
            Workspace <ChevronRight size={14} /> <b>{section}</b>
          </div>
          <div className="topActions">
            <button
              className="icon"
              onClick={() => setLight(!light)}
              aria-label="Toggle color theme"
            >
              {light ? <Sun size={18} /> : <Moon size={18} />}
            </button>
            <button className="accountBtn" onClick={() => setModal("account")}>
              <LogIn size={16} />
              {user ? "Account" : "Sign in"}
            </button>
          </div>
        </header>
        <div className="content">
          {error && (
            <div role="alert" className="error">
              {error}
              <button onClick={() => setError("")}>Dismiss</button>
            </div>
          )}
          {section === "Overview" && (
            <>
              <div className="heading">
                <div>
                  <div className="eyebrow">
                    <span className="goldline" /> Estate workspace
                  </div>
                  <h1>Estate overview</h1>
                  <p>Manage your estate from catalog to collection.</p>
                </div>
                <button className="primary" onClick={() => setModal("estate")}>
                  <Plus size={18} /> New estate
                </button>
              </div>
              {estate && (
                <>
                  <section className="hero">
                    <div
                      className="heroImage"
                      style={
                        estate.cover_image
                          ? {
                              backgroundImage:
                                "linear-gradient(90deg,#191915 0%,rgba(25,25,21,.94) 22%,rgba(25,25,21,.55) 48%,rgba(25,25,21,.06) 100%),url(" +
                                JSON.stringify(estate.cover_image) +
                                ")",
                              backgroundSize: "cover",
                              backgroundPosition: "center",
                            }
                          : undefined
                      }
                    />
                    <div className="heroContent">
                      <span className="pill">
                        <span className="dot" />
                        {estate.state}
                      </span>
                      <h2>{estate.title}</h2>
                      <div className="meta">
                        <span>
                          <MapPin size={15} />
                          {estate.city}
                        </span>
                        <span>
                          <CalendarDays size={15} />
                          {estate.starts_at
                            ? new Date(estate.starts_at).toLocaleDateString()
                            : "Date to be scheduled"}
                        </span>
                      </div>
                      <div className="heroLinks">
                        <button
                          className="heroButton"
                          onClick={() => go("Inventory")}
                        >
                          Explore inventory <ArrowUpRight size={16} />
                        </button>
                        <a className="heroButton" href={"/sale/" + estate.slug}>
                          Public storefront <ArrowUpRight size={16} />
                        </a>
                      </div>
                    </div>
                  </section>
                  <div className="sectionTitle">
                    <h2>Estate at a glance</h2>
                    <span>Current estate</span>
                  </div>
                  <div className="metrics">
                    {[
                      [
                        Boxes,
                        "Total lots",
                        String(lots.length),
                        "Catalog inventory",
                      ],
                      [
                        Gavel,
                        "Active lots",
                        String(count("OPEN") + count("EXTENDED")),
                        "Open for bidding",
                      ],
                      [
                        CircleDollarSign,
                        "Hammer total",
                        money(
                          lots
                            .filter((l) => l.state === "SOLD")
                            .reduce((a, l) => a + l.price, 0),
                        ),
                        "Sold lots only",
                      ],
                      [
                        Check,
                        "Collected",
                        String(
                          lots.filter(
                            (l) =>
                              (l as Lot & { collected: boolean }).collected,
                          ).length,
                        ),
                        "Items collected",
                      ],
                    ].map(([Icon, label, value, sub]) => {
                      const I = Icon as typeof Boxes;
                      return (
                        <div className="metric" key={String(label)}>
                          <div className="metricIcon">
                            <I size={20} />
                          </div>
                          <span>{String(label)}</span>
                          <strong>{String(value)}</strong>
                          <small>{String(sub)}</small>
                        </div>
                      );
                    })}
                  </div>
                  <div className="sectionTitle">
                    <h2>Room explorer</h2>
                    <button className="textBtn" onClick={() => go("Inventory")}>
                      View catalog <ArrowUpRight size={15} />
                    </button>
                  </div>
                  <div className="roomGrid">
                    {rooms.slice(0, 4).map((r, i) => (
                      <button
                        className="roomCard"
                        key={r}
                        onClick={() => {
                          go("Inventory");
                          setRoom(r);
                        }}
                      >
                        <div
                          className="roomPhoto"
                          style={{
                            backgroundImage:
                              "url(" +
                              [
                                "/sofa.jpg",
                                "/estate.jpg",
                                "/interior.jpg",
                                "/estate.jpg",
                              ][i % 4] +
                              ")",
                          }}
                        />
                        <div className="roomInfo">
                          <b>{r}</b>
                          <span>
                            {lots.filter((l) => l.room === r).length} lots{" "}
                            <ChevronRight size={14} />
                          </span>
                        </div>
                      </button>
                    ))}
                  </div>
                </>
              )}
            </>
          )}
          {(section === "Inventory" || section === "Estates") && (
            <>
              <div className="heading">
                <div>
                  <div className="eyebrow">
                    <span className="goldline" /> Catalog
                  </div>
                  <h1>
                    {section === "Estates" ? "Estates" : "Inventory explorer"}
                  </h1>
                  <p>
                    {section === "Estates"
                      ? "Select an estate to manage its workspace."
                      : "Browse lots by room, condition and category."}
                  </p>
                </div>
                <button
                  className="primary"
                  onClick={() =>
                    setModal(section === "Estates" ? "estate" : "lot")
                  }
                >
                  <Plus size={18} />{" "}
                  {section === "Estates" ? "New estate" : "Add lot"}
                </button>
              </div>
              {section === "Estates" ? (
                <div className="panel">
                  {estates.map((e) => (
                    <button
                      className="listRow"
                      key={e.id}
                      onClick={() => {
                        setSelected(e.id);
                        go("Overview");
                      }}
                    >
                      {e.title}
                      <span>
                        {e.state} <ChevronRight size={16} />
                      </span>
                    </button>
                  ))}
                </div>
              ) : (
                <>
                  <div className="filters">
                    <button
                      className="secondary"
                      onClick={() => setModal("bulk")}
                    >
                      Catalog tools
                    </button>
                    <label className="search">
                      <Search size={18} />
                      <input
                        placeholder="Search lots, rooms or categories"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                      />
                    </label>
                    <button
                      className="secondary"
                      onClick={() => setTableView(!tableView)}
                    >
                      {tableView ? "Photo view" : "Table view"}
                    </button>
                    <select
                      value={room}
                      onChange={(e) => setRoom(e.target.value)}
                      aria-label="Filter by room"
                    >
                      <option>All rooms</option>
                      {rooms.map((r) => (
                        <option key={r}>{r}</option>
                      ))}
                    </select>
                  </div>
                  {catalog.isError && (
                    <p role="alert">Catalog search failed.</p>
                  )}
                  {tableView ? (
                    <LotTable
                      lots={filtered}
                      onSelect={(id) => {
                        setLotId(id);
                        setModal("detail");
                      }}
                    />
                  ) : (
                    <div className="lotGrid">
                      {filtered.map((l) => (
                        <button
                          className="lotCard"
                          key={l.id}
                          onClick={() => {
                            setLotId(l.id);
                            setModal("detail");
                          }}
                        >
                          <img src={l.image || "/interior.jpg"} alt="" />
                          <div>
                            <small>
                              Lot {String(l.number).padStart(3, "0")} · {l.room}
                            </small>
                            <h3>{l.title}</h3>
                            <span>Opening {money(l.opening)}</span>
                          </div>
                        </button>
                      ))}
                    </div>
                  )}
                </>
              )}
            </>
          )}
          {section === "Live auction" && (
            <>
              <div className="heading">
                <div>
                  <div className="eyebrow">
                    <span className="goldline" /> Auction room
                  </div>
                  <h1>Live auction</h1>
                  <p>
                    {connected
                      ? "Connected to auction server"
                      : "Reconnecting to auction server"}
                  </p>
                </div>
                <button className="primary" onClick={() => setModal("control")}>
                  <Gavel size={16} /> Control room
                </button>
              </div>
              {chosen && (
                <div className="liveGrid">
                  <div className="panel queue">
                    <h3>Lot sequence</h3>
                    {lots.map((l) => (
                      <button
                        className={
                          "listRow " + (chosen.id === l.id ? "highlight" : "")
                        }
                        key={l.id}
                        onClick={() => setLotId(l.id)}
                      >
                        <span>
                          {l.number}. {l.title}
                        </span>
                        <small>{l.state}</small>
                      </button>
                    ))}
                  </div>
                  <div className="panel livePhoto">
                    <motion.img
                      key={chosen.id}
                      initial={{ opacity: reducedMotion ? 1 : 0.65 }}
                      animate={{ opacity: 1 }}
                      transition={{ duration: reducedMotion ? 0 : 0.2 }}
                      src={chosen.image || "/estate.jpg"}
                      alt={chosen.title}
                    />
                    <div>
                      <small>
                        Lot {chosen.number} · {chosen.room}
                      </small>
                      <h2>{chosen.title}</h2>
                      <p>{chosen.condition}</p>
                      <p>{chosen.description}</p>
                    </div>
                  </div>
                  <div className="panel bidPanel">
                    <span className="pill">{chosen.state}</span>
                    <h3>Time remaining</h3>
                    <strong className="timer">
                      {chosen.deadline && now
                        ? Math.max(
                            0,
                            Math.ceil(
                              (Date.parse(chosen.deadline) - now - offset) /
                                1000,
                            ),
                          ) + "s"
                        : "—"}
                    </strong>
                    <h3>Current bid</h3>
                    <strong>{money(chosen.price)}</strong>
                    <p>Opening bid {money(chosen.opening)}</p>
                    {activity?.leading && (
                      <span className="pill">You are leading</span>
                    )}
                    <h3>Recent bids</h3>
                    <div>
                      {activity?.events.map((ev) => (
                        <p key={ev.seq}>
                          {money(ev.price)} ·{" "}
                          {new Date(ev.created_at).toLocaleTimeString()}
                        </p>
                      ))}
                    </div>
                    <button
                      className="primary"
                      disabled={
                        !connected ||
                        !now ||
                        !chosen.deadline ||
                        Date.parse(chosen.deadline) <= now + offset ||
                        !["OPEN", "EXTENDED"].includes(chosen.state)
                      }
                      onClick={() => setModal("bid")}
                    >
                      Place maximum bid
                    </button>
                    <button
                      className="secondary"
                      onClick={() => setModal("saleRegister")}
                    >
                      Register for sale
                    </button>
                  </div>
                </div>
              )}
            </>
          )}
          {["Invoices", "Pickups", "Reports"].includes(section) && (
            <>
              <div className="heading">
                <div>
                  <div className="eyebrow">
                    <span className="goldline" /> Operations
                  </div>
                  <h1>{section}</h1>
                  <p>{estate?.title}</p>
                </div>
              </div>
              <Operations section={section} estateId={selected} />
              {section === "Reports" && <RoomAnalytics estateId={selected} />}
            </>
          )}
          {!estate && section === "Overview" && (
            <div className="panel">
              No estate selected. Sign in or create an estate.
            </div>
          )}
        </div>
      </main>
      {modal && (
        <Dialog
          label={modal}
          onClose={() => {
            setModal("");
            setError("");
          }}
        >
          <button
            className="close"
            onClick={() => setModal("")}
            aria-label="Close"
          >
            <X size={20} />
          </button>
          {modal === "account" && (
            <>
              <h2>Workspace account</h2>
              {user ? (
                <>
                  <p>
                    {user.email} · {user.role}
                  </p>
                  <button
                    className="primary"
                    onClick={() => run(() => api("/auth/logout", {}))}
                  >
                    Sign out
                  </button>
                </>
              ) : (
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    const f = new FormData(e.currentTarget);
                    void run(() =>
                      api("/auth/login", {
                        Email: f.get("email"),
                        Password: f.get("password"),
                      }),
                    );
                  }}
                >
                  <label>
                    Email
                    <input name="email" type="email" required />
                  </label>
                  <label>
                    Password
                    <input name="password" type="password" required />
                  </label>
                  <Button>Sign in</Button>
                  <button
                    type="button"
                    className="secondary"
                    onClick={() => setModal("register")}
                  >
                    Create bidder account
                  </button>
                  <button
                    type="button"
                    className="secondary"
                    onClick={() => setModal("reset")}
                  >
                    Reset password
                  </button>
                </form>
              )}
            </>
          )}
          {modal === "verifyNotice" && (
            <>
              <h2>Check your email</h2>
              <p>Follow the verification link to activate your account.</p>
            </>
          )}
          {modal === "reset" && (
            <>
              <h2>Reset password</h2>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  void run(async () => {
                    await api("/auth/reset", { Email: f.get("email") });
                    alert(
                      "If the account exists, a reset link has been queued.",
                    );
                  });
                }}
              >
                <label>
                  Email
                  <input type="email" name="email" required />
                </label>
                <Button>Request reset</Button>
              </form>
            </>
          )}
          {modal === "verify" && (
            <>
              <h2>Complete account request</h2>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  const p = new URLSearchParams(location.search);
                  void run(async () => {
                    await api("/auth/confirm", {
                      Token: p.get("verify"),
                      Password: f.get("password") || "",
                    });
                    history.replaceState(null, "", "/");
                    alert("Account request completed.");
                  });
                }}
              >
                {new URLSearchParams(
                  typeof location === "undefined" ? "" : location.search,
                ).get("kind") === "reset" && (
                  <label>
                    New password
                    <input
                      name="password"
                      type="password"
                      minLength={12}
                      required
                    />
                  </label>
                )}
                <Button>Confirm</Button>
              </form>
            </>
          )}
          {modal === "register" && (
            <>
              <h2>Create bidder account</h2>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  void run(async () => {
                    await api("/auth/register", {
                      Email: f.get("email"),
                      Password: f.get("password"),
                    });
                    try {
                      await api("/auth/login", {
                        Email: f.get("email"),
                        Password: f.get("password"),
                      });
                    } catch {
                      setTimeout(() => setModal("verifyNotice"), 100);
                    }
                  });
                }}
              >
                <label>
                  Email
                  <input name="email" type="email" required />
                </label>
                <label>
                  Password
                  <input
                    name="password"
                    type="password"
                    minLength={12}
                    maxLength={72}
                    required
                  />
                </label>
                <Button>Create account</Button>
              </form>
            </>
          )}
          {modal === "account" && user && (
            <button className="secondary" onClick={() => setModal("purchases")}>
              My invoices and pickups
            </button>
          )}
          {modal === "notifications" && <NotificationPanel />}
          {modal === "account" && user && (
            <Button
              variant="secondary"
              onClick={() => setModal("notifications")}
            >
              Notifications and preferences
            </Button>
          )}
          {modal === "watchlist" && <Watchlist />}
          {modal === "account" && user && (
            <Button variant="secondary" onClick={() => setModal("watchlist")}>
              My watchlist
            </Button>
          )}
          {modal === "purchases" && (
            <>
              <h2>My invoices</h2>
              <BuyerInvoices />
            </>
          )}
          {modal === "bulk" && (
            <CatalogTools
              estateId={selected}
              onChange={() => {
                void refresh();
              }}
            />
          )}
          {modal === "saleRegister" && (
            <>
              <h2>Register for sale</h2>
              <p>{estate?.terms || "No additional sale terms."}</p>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  void run(() =>
                    api("/estates/" + selected + "/register", {
                      Accepted: f.has("accepted"),
                    }),
                  );
                }}
              >
                {estate?.terms && (
                  <label>
                    <input name="accepted" type="checkbox" required /> I accept
                    the sale terms
                  </label>
                )}
                <Button>Register</Button>
              </form>
            </>
          )}
          {modal === "bidders" && <BidderApproval estateId={selected} />}
          {modal === "estate" && (
            <EstateWizard
              onCreate={async (values) => {
                const v = await api<{ id: string }>("/estates", values);
                setSelected(v.id);
                go("Overview");
                await init();
                setModal("");
                setModal("estateSettings");
              }}
            />
          )}
          {modal === "estateSettings" && (
            <EstateSettings
              estateId={selected}
              onDone={() => {
                setModal("");
                void refresh();
              }}
            />
          )}

          {modal === "lot" && (
            <>
              <h2>Add catalog lot</h2>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  void run(async () => {
                    let image = String(f.get("image") || "");
                    const file = f.get("photo");
                    if (file instanceof File && file.size) {
                      const upload = new FormData();
                      upload.set("image", file);
                      const res = await fetch(
                        "/api/estates/" + selected + "/media",
                        { method: "POST", body: upload },
                      );
                      if (!res.ok) throw Error("Image upload failed");
                      image = (await res.json()).url;
                    }
                    return api("/estates/" + selected + "/lots", {
                      Title: f.get("title"),
                      Description: f.get("description"),
                      Room: f.get("room"),
                      Category: f.get("category"),
                      Condition: f.get("condition"),
                      Image: image,
                      Opening: Number(f.get("opening")) * 100,
                      Increment: Number(f.get("increment")) * 100,
                    });
                  });
                }}
              >
                {[
                  "title",
                  "description",
                  "room",
                  "category",
                  "condition",
                  "image",
                  "opening",
                  "increment",
                ].map((k) => (
                  <label key={k}>
                    {k}
                    <input
                      name={k}
                      required={k !== "image"}
                      type={
                        ["opening", "increment"].includes(k) ? "number" : "text"
                      }
                      min="1"
                    />
                  </label>
                ))}
                <label>
                  Lot photograph
                  <input
                    type="file"
                    name="photo"
                    accept="image/jpeg,image/png"
                    capture="environment"
                  />
                </label>
                <Button>Save lot</Button>
              </form>
            </>
          )}
          {modal === "edit" && chosen && (
            <LotEditor
              id={chosen.id}
              estateId={selected}
              onSaved={() => {
                setModal("");
                void refresh();
              }}
            />
          )}
          {modal === "detail" && chosen && (
            <>
              <img
                className="detailImg"
                src={chosen.image || "/interior.jpg"}
                alt={chosen.title}
              />
              <small>
                Lot {chosen.number} · {chosen.room}
              </small>
              <h2>{chosen.title}</h2>
              <p>{chosen.description}</p>
              <p>Condition: {chosen.condition}</p>
              <p>Opening bid {money(chosen.opening)}</p>
              {user &&
                ["admin", "operator", "cataloger"].includes(user.role) && (
                  <Button variant="secondary" onClick={() => setModal("edit")}>
                    Edit lot
                  </Button>
                )}
              {user && (
                <Button
                  variant="secondary"
                  onClick={() =>
                    run(() =>
                      api("/lots/" + chosen.id + "/watch", { Watching: true }),
                    )
                  }
                >
                  Add to watchlist
                </Button>
              )}
              <a
                className="secondary"
                href={"/estates/" + selected + "/labels?lot=" + chosen.id}
                target="_blank"
                rel="noreferrer"
              >
                Print lot label
              </a>
              <button
                className="primary"
                onClick={() => {
                  setModal("");
                  go("Live auction");
                }}
              >
                Auction room
              </button>
            </>
          )}
          {modal === "control" && (
            <>
              <h2>Auction controls</h2>
              {estate?.demo && (
                <button
                  className="secondary"
                  onClick={() =>
                    run(() => api("/estates/" + selected + "/demo-bid", {}))
                  }
                >
                  Simulate competing bid
                </button>
              )}
              <p>Actions are recorded in the audit log.</p>
              {[
                ["publish", "Publish catalog"],
                ["schedule", "Schedule auction"],
                ["open", "Start auction / open next lot"],
                ["pause", "Pause auction"],
                ["resume", "Resume auction"],
                ["end", "End auction"],
                ["pickup", "Begin pickup"],
                ["disposition", "Begin disposition"],
                ["archive", "Archive estate"],
              ].map(([action, label]) => (
                <button
                  className="secondary"
                  key={action}
                  onClick={() => {
                    if (confirm("Confirm " + label + "?"))
                      void run(() =>
                        api("/estates/" + selected + "/control", {
                          Action: action,
                        }),
                      );
                  }}
                >
                  {label}
                </button>
              ))}
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  if (confirm("Cancel this lot?"))
                    void run(() =>
                      api("/estates/" + selected + "/control", {
                        Action: "cancel",
                        Lot: f.get("lot"),
                        Reason: f.get("reason"),
                      }),
                    );
                }}
              >
                <label>
                  Lot
                  <select name="lot">
                    {lots
                      .filter(
                        (l) =>
                          !["SOLD", "UNSOLD", "CANCELLED"].includes(l.state),
                      )
                      .map((l) => (
                        <option value={l.id} key={l.id}>
                          {l.number}. {l.title}
                        </option>
                      ))}
                  </select>
                </label>
                <label>
                  Cancellation reason
                  <input name="reason" required />
                </label>
                <button className="secondary">Cancel lot</button>
              </form>
            </>
          )}
          {modal === "bid" && chosen && (
            <>
              <h2>Confirm maximum bid</h2>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  void run(() =>
                    api("/lots/" + chosen.id + "/bid", {
                      Maximum: Number(f.get("max")) * 100,
                      Key: crypto.randomUUID(),
                    }),
                  );
                }}
              >
                <label>
                  Maximum in USD
                  <input type="number" min="1" name="max" required />
                </label>
                <p>Your maximum is private. Bids are binding.</p>
                <Button>Confirm bid</Button>
              </form>
            </>
          )}
          {modal === "team" && (
            <>
              <h2>Assign team member</h2>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  void run(() =>
                    api("/estates/" + selected + "/team", {
                      Email: f.get("email"),
                      Role: f.get("role"),
                    }),
                  );
                }}
              >
                <label>
                  Verified account email
                  <input name="email" type="email" required />
                </label>
                <label>
                  Role
                  <select name="role">
                    {["operator", "cataloger", "attendant", "owner"].map(
                      (r) => (
                        <option key={r}>{r}</option>
                      ),
                    )}
                  </select>
                </label>
                <Button>Save member</Button>
              </form>
            </>
          )}
          {modal === "settings" && (
            <>
              <h2>Workspace settings</h2>
              {user?.role === "admin" && (
                <button className="secondary" onClick={() => setModal("team")}>
                  Manage team
                </button>
              )}
              <button
                className="secondary"
                onClick={() => setModal("estateSettings")}
              >
                Configure estate and pickup windows
              </button>
              <button className="secondary" onClick={() => setModal("bidders")}>
                Manage bidder approvals
              </button>
              <button className="secondary" onClick={() => setLight(!light)}>
                Switch to {light ? "dark" : "light"} theme
              </button>
            </>
          )}
          {error && (
            <p role="alert" className="error">
              {error}
            </p>
          )}
        </Dialog>
      )}
    </div>
  );
}
type Invoice = {
  demo?: boolean;
  id: string;
  hammer: number;
  premium: number;
  tax: number;
  status: string;
  estate_id: string;
  currency: string;
};
type Window = {
  id: string;
  starts_at: string;
  remaining: number;
  heavy_remaining: number;
  instructions?: string;
  vehicle_restrictions?: string;
  loading_assistance?: boolean;
};
function BuyerInvoices() {
  const [items, setItems] = useState<Invoice[]>([]),
    [windows, setWindows] = useState<Window[]>([]),
    [target, setTarget] = useState(""),
    [err, setErr] = useState("");
  const [bookings, setBookings] = useState<BookingInfo[]>([]),
    [heavy, setHeavy] = useState(false);
  const load = useCallback(() => {
    api<BookingInfo[]>("/account/pickups")
      .then(setBookings)
      .catch(() => {});
    api<Invoice[]>("/account/invoices")
      .then(setItems)
      .catch((e) => setErr(String(e)));
  }, []);
  useEffect(load, [load]);
  const act = async (fn: () => Promise<unknown>) => {
    try {
      await fn();
      load();
      setTarget("");
      setErr("");
    } catch (e) {
      setErr(String(e));
    }
  };
  return (
    <>
      {err && <p role="alert">{err}</p>}
      {bookings.map((b) => (
        <div className="panel" key={b.id}>
          <h3>Pickup confirmation</h3>
          <p>{new Date(b.starts_at).toLocaleString()}</p>
          <img
            width="140"
            height="140"
            src={"/api/account/pickups/" + b.id + "/qr"}
            alt="Pickup pass QR code"
          />
          <a
            className="secondary"
            href={"/account/pickups/" + b.id + "/print"}
            target="_blank"
            rel="noreferrer"
          >
            Print pickup pass
          </a>
          <BookingActions booking={b} onChange={load} />
        </div>
      ))}
      {items.length === 0 && <p>No invoices yet.</p>}
      {items.map((i) => (
        <div className="panel" key={i.id}>
          <b>
            {money(i.hammer + i.premium + i.tax)} · {i.status}
          </b>
          <p>
            Hammer {money(i.hammer)} · Premium {money(i.premium)} · Tax{" "}
            {money(i.tax)}
          </p>
          <a
            className="secondary"
            href={"/account/invoices/" + i.id + "/print"}
            target="_blank"
            rel="noreferrer"
          >
            Print {i.status === "paid" ? "receipt" : "invoice"}
          </a>
          {i.status === "pending" ? (
            <>
              {i.demo ? (
                <button
                  className="secondary"
                  onClick={() =>
                    act(() => api("/invoices/" + i.id + "/simulate", {}))
                  }
                >
                  Demo payment
                </button>
              ) : (
                <>
                  <button
                    className="secondary"
                    onClick={() =>
                      act(async () => {
                        const v = await api<{ url: string }>(
                          "/invoices/" + i.id + "/checkout",
                          {},
                        );
                        location.href = v.url;
                      })
                    }
                  >
                    Pay with Stripe
                  </button>
                  <button
                    className="secondary"
                    onClick={() =>
                      act(async () => {
                        const v = await api<{ url: string }>(
                          "/invoices/" + i.id + "/authorize",
                          {},
                        );
                        location.href = v.url;
                      })
                    }
                  >
                    Authorize payment
                  </button>
                </>
              )}
            </>
          ) : (
            <button
              className="secondary"
              onClick={() =>
                act(async () => {
                  setWindows(
                    await api<Window[]>("/estates/" + i.estate_id + "/windows"),
                  );
                  setTarget(i.id);
                })
              }
            >
              Book pickup
            </button>
          )}
          {target === i.id && (
            <label>
              <input
                type="checkbox"
                checked={heavy}
                onChange={(e) => setHeavy(e.target.checked)}
              />{" "}
              Heavy-item pickup
            </label>
          )}
          {target === i.id &&
            windows.map((w) => (
              <button
                key={w.id}
                className="listRow"
                disabled={!w.remaining || (heavy && !w.heavy_remaining)}
                onClick={() =>
                  act(() =>
                    api("/invoices/" + i.id + "/book", {
                      Window: w.id,
                      Heavy: heavy,
                    }),
                  )
                }
              >
                {new Date(w.starts_at).toLocaleString()} · {w.remaining} spaces
              </button>
            ))}
        </div>
      ))}
    </>
  );
}
const reportLabels: Record<string, string> = {
  inventory: "Inventory lots",
  sold: "Sold lots",
  unsold: "Unsold lots",
  collected: "Collected lots",
  uncollected: "Uncollected lots",
  hammer: "Hammer total",
  premium: "Buyer premiums",
  tax: "Tax",
  paid: "Payments received",
  outstanding: "Outstanding balance",
  refunds: "Refunds",
  processingFees: "Processing fees",
  operatorCommission: "Operator commission",
  netEstateProceeds: "Net estate proceeds",
  dispositions: "Disposition counts",
};
const moneyFields = new Set([
  "hammer",
  "premium",
  "tax",
  "paid",
  "outstanding",
  "refunds",
  "processingFees",
  "operatorCommission",
  "netEstateProceeds",
]);
function Operations({
  section,
  estateId,
}: {
  section: string;
  estateId: string;
}) {
  const [err, setErr] = useState(""),
    [version, setVersion] = useState(0),
    [pass, setPass] = useState(""),
    [lot, setLot] = useState("");
  const ledger = useQuery({
    queryKey: ["ledger", estateId, section, version],
    queryFn: () =>
      api<unknown>("/estates/" + estateId + "/" + section.toLowerCase()),
    enabled: !!estateId,
  });
  const data = ledger.data;
  const submit = async (
    e: React.FormEvent<HTMLFormElement>,
    action: string,
  ) => {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    try {
      await api("/estates/" + estateId + "/" + action, Object.fromEntries(f));
      setVersion((v) => v + 1);
      setErr("");
      setPass("");
      setLot("");
      e.currentTarget.reset();
    } catch (e) {
      setErr(String(e));
    }
  };
  return (
    <div className="panel">
      <h2>{section} ledger</h2>
      {err && <p role="alert">{err}</p>}
      {section === "Reports" && Boolean(data) && (
        <div className="heroLinks">
          <button className="secondary" onClick={() => window.print()}>
            Print / PDF
          </button>
          <button
            className="secondary"
            onClick={() => {
              const a = document.createElement("a");
              a.href = URL.createObjectURL(
                new Blob([JSON.stringify(data, null, 2)], {
                  type: "application/json",
                }),
              );
              a.download = "estate-report.json";
              a.click();
              URL.revokeObjectURL(a.href);
            }}
          >
            Export JSON
          </button>
          <button
            className="secondary"
            onClick={() => {
              const rows = Object.entries(data as Record<string, unknown>).map(
                ([k, v]) =>
                  [k, String(v)]
                    .map((x) => '"' + x.replaceAll('"', '""') + '"')
                    .join(","),
              );
              const a = document.createElement("a");
              a.href = URL.createObjectURL(
                new Blob([rows.join("\n")], { type: "text/csv" }),
              );
              a.download = "estate-report.csv";
              a.click();
              URL.revokeObjectURL(a.href);
            }}
          >
            Export summary CSV
          </button>
          <button
            className="secondary"
            onClick={() => {
              void api<Record<string, unknown>[]>(
                "/estates/" + estateId + "/report-lines",
              )
                .then((lines) => {
                  if (!lines.length) return;
                  const keys = Object.keys(lines[0]);
                  const escape = (v: unknown) =>
                    '"' +
                    (typeof v === "object"
                      ? JSON.stringify(v)
                      : String(v ?? "")
                    ).replaceAll('"', '""') +
                    '"';
                  const csv = [
                    keys.map(escape).join(","),
                    ...lines.map((row) =>
                      keys.map((k) => escape(row[k])).join(","),
                    ),
                  ].join("\n");
                  const a = document.createElement("a");
                  a.href = URL.createObjectURL(
                    new Blob([csv], { type: "text/csv" }),
                  );
                  a.download = "estate-lot-reconciliation.csv";
                  a.click();
                  URL.revokeObjectURL(a.href);
                })
                .catch((e) => setErr(String(e)));
            }}
          >
            Export lot reconciliation
          </button>
        </div>
      )}
      {section === "Reports" &&
      data &&
      typeof data === "object" &&
      !Array.isArray(data) ? (
        <div className="metrics">
          {Object.entries(data).map(([k, v]) => (
            <div className="metric" key={k}>
              <span>{reportLabels[k] || k}</span>
              <strong>
                {typeof v === "number" && moneyFields.has(k)
                  ? money(v)
                  : v === null
                    ? "Pending reconciliation"
                    : typeof v === "object"
                      ? JSON.stringify(v)
                      : String(v)}
              </strong>
            </div>
          ))}
        </div>
      ) : section === "Invoices" && Array.isArray(data) && data.length ? (
        data.map((row, i) => (
          <InvoiceOperations
            key={i}
            row={row}
            onChange={() => setVersion((v) => v + 1)}
          />
        ))
      ) : section === "Pickups" && Array.isArray(data) && data.length ? (
        data.map((row, i) => (
          <PickupWindow
            key={i}
            row={row}
            onCollect={async (pass, lot) => {
              await api("/estates/" + estateId + "/collect", {
                Pass: pass,
                Lot: lot,
              });
              setVersion((v) => v + 1);
            }}
          />
        ))
      ) : Array.isArray(data) && data.length ? (
        data.map((row, i) => <pre key={i}>{JSON.stringify(row, null, 2)}</pre>)
      ) : (
        <p>No records yet.</p>
      )}
      {section === "Pickups" && (
        <form className="opsForm" onSubmit={(e) => submit(e, "collect")}>
          <h3>Record collection</h3>
          <QRScanner
            onScan={(value) => {
              if (value.startsWith("lotnight:lot:")) setLot(value.slice(13));
              else setPass(value);
            }}
          />
          <label>
            Pickup pass
            <input
              name="Pass"
              value={pass}
              onChange={(e) => setPass(e.target.value)}
              required
            />
          </label>
          <label>
            Lot ID
            <input
              name="Lot"
              value={lot}
              onChange={(e) => setLot(e.target.value)}
              required
            />
          </label>
          <Button>Confirm collection</Button>
        </form>
      )}
      {section === "Reports" && (
        <DispositionTools
          estateId={estateId}
          onChange={() => setVersion((v) => v + 1)}
        />
      )}
    </div>
  );
}

function EstateWizard({
  onCreate,
}: {
  onCreate: (v: Record<string, string>) => Promise<void>;
}) {
  const [step, setStep] = useState(0),
    [values, setValues] = useState<Record<string, string>>({ Timezone: "UTC" }),
    [err, setErr] = useState("");
  const fields =
    step === 0 ? ["Title", "Description"] : ["City", "Address", "Timezone"];
  const { register, handleSubmit } = useForm<Record<string, string>>({
    defaultValues: { Timezone: "UTC" },
    shouldUnregister: false,
  });
  return (
    <>
      <h2>Create estate</h2>
      <p>
        Step {step + 1} of 2 ·{" "}
        {step === 0 ? "Estate details" : "Property location"}
      </p>
      {err && <p role="alert">{err}</p>}
      <form
        onSubmit={handleSubmit((f) => {
          const next = { ...values, ...f };
          const parsed = z
            .object(
              Object.fromEntries(fields.map((k) => [k, z.string().min(1)])),
            )
            .safeParse(next);
          if (!parsed.success) {
            setErr("Complete the required fields.");
            return;
          }
          setErr("");
          setValues(next);
          if (step === 0) setStep(1);
          else void onCreate(next).catch((e) => setErr(String(e)));
        })}
      >
        {fields.map((k) => (
          <label key={k}>
            {k}
            <input {...register(k)} required defaultValue={values[k] || ""} />
          </label>
        ))}
        <div className="heroLinks">
          {step === 1 && (
            <button
              type="button"
              className="secondary"
              onClick={() => setStep(0)}
            >
              Back
            </button>
          )}
          <Button>{step === 0 ? "Continue" : "Create estate"}</Button>
        </div>
      </form>
    </>
  );
}
function EstateSettings({
  estateId,
  onDone,
}: {
  estateId: string;
  onDone: () => void;
}) {
  const [err, setErr] = useState(""),
    [data, setData] = useState<Record<string, unknown> | null>(null),
    [tab, setTab] = useState("Estate");
  useEffect(() => {
    api<Detail>("/estates/" + estateId)
      .then((v) => setData(v.estate as unknown as Record<string, unknown>))
      .catch((e) => setErr(String(e)));
  }, [estateId]);
  const submit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    try {
      if (tab === "Pickup") {
        await api("/estates/" + estateId + "/windows", {
          StartsAt: new Date(String(f.get("starts"))).toISOString(),
          Capacity: Number(f.get("capacity")),
          HeavyCapacity: Number(f.get("heavy")),
          RescheduleMinutes: Number(f.get("cutoff")),
          LoadingAssistance: f.has("loading"),
          Instructions: f.get("instructions"),
          VehicleRestrictions: f.get("vehicles"),
        });
        setErr("Pickup window saved.");
        return;
      }
      let cover = String(data?.cover_image || "");
      const photo = f.get("cover");
      if (photo instanceof File && photo.size) {
        const upload = new FormData();
        upload.set("image", photo);
        const response = await fetch("/api/estates/" + estateId + "/media", {
          method: "POST",
          body: upload,
        });
        if (!response.ok) throw Error("Cover upload failed");
        cover = (await response.json()).url;
      }
      const v = Object.fromEntries(f);
      await api("/estates/" + estateId + "/settings", {
        CoverImage: cover,
        ContactEmail: v.contact,
        PickupInstructions: v.pickupInstructions,
        PreviewAt: v.preview ? new Date(String(v.preview)).toISOString() : null,
        Title: v.Title,
        Description: v.Description,
        Address: v.Address,
        City: v.City,
        Timezone: v.Timezone,
        Terms: v.Terms,
        PublicAddress: f.has("public"),
        ApprovalRequired: f.has("approval"),
        CommissionBps: Math.round(Number(v.commission) * 100),
        PremiumBps: Math.round(Number(v.premium) * 100),
        TaxBps: Math.round(Number(v.tax) * 100),
        DurationSeconds: Number(v.duration),
        SoftWindow: Number(v.soft),
        ExtensionSeconds: Number(v.extension),
        PaymentDeadlineHours: Number(v.deadline),
        AuctionMode: v.mode,
        ConcurrentLots: Number(v.slots),
        StaggerSeconds: Number(v.stagger),
        StartsAt: v.starts ? new Date(String(v.starts)).toISOString() : null,
      });
      onDone();
    } catch (e) {
      setErr(String(e));
    }
  };
  return (
    <>
      <h2>Estate settings</h2>
      <div className="heroLinks">
        {["Estate", "Pickup"].map((t) => (
          <button className="secondary" key={t} onClick={() => setTab(t)}>
            {t}
          </button>
        ))}
      </div>
      {err && <p role="status">{err}</p>}
      {data && (
        <form key={tab} onSubmit={submit}>
          {tab === "Pickup" ? (
            <>
              <label>
                Window start
                <input type="datetime-local" name="starts" required />
              </label>
              <label>
                Capacity
                <input type="number" min="1" name="capacity" required />
              </label>
              <label>
                Heavy-item spaces
                <input
                  type="number"
                  min="0"
                  name="heavy"
                  defaultValue="0"
                  required
                />
              </label>
              <label>
                Reschedule cutoff in minutes
                <input
                  type="number"
                  min="0"
                  name="cutoff"
                  defaultValue="60"
                  required
                />
              </label>
              <label>
                <input type="checkbox" name="loading" /> Loading assistance
                available
              </label>
              <label>
                Instructions
                <input name="instructions" />
              </label>
              <label>
                Vehicle restrictions
                <input name="vehicles" />
              </label>
            </>
          ) : (
            <>
              {[
                ["Title", data.title],
                ["Description", data.description],
                ["Address", data.address],
                ["City", data.city],
                ["Timezone", data.timezone],
                ["Terms", data.terms],
                ["premium", Number(data.premium_bps || 0) / 100],
                ["tax", Number(data.tax_bps || 0) / 100],
                ["commission", Number(data.commission_bps || 0) / 100],
                ["duration", data.duration_seconds || 75],
                ["soft", data.soft_window || 10],
                ["extension", data.extension_seconds || 15],
              ].map(([k, v]) => (
                <label key={String(k)}>
                  {String(k)}
                  <input
                    name={String(k)}
                    defaultValue={String(v || "")}
                    required={k !== "Terms" && k !== "Address"}
                  />
                </label>
              ))}
              <label>
                <input
                  type="checkbox"
                  name="public"
                  defaultChecked={Boolean(data.public_address)}
                />{" "}
                Disclose address publicly
              </label>
              <label>
                Estate cover photograph
                <input name="cover" type="file" accept="image/jpeg,image/png" />
              </label>
              <label>
                Public contact email
                <input
                  name="contact"
                  type="email"
                  defaultValue={String(data.contact_email || "")}
                />
              </label>
              <label>
                Pickup instructions
                <input
                  name="pickupInstructions"
                  defaultValue={String(data.pickup_instructions || "")}
                />
              </label>
              <label>
                Preview start (local time)
                <input
                  name="preview"
                  type="datetime-local"
                  defaultValue={
                    typeof data.preview_at === "string"
                      ? new Date(
                          Date.parse(data.preview_at) -
                            new Date(data.preview_at).getTimezoneOffset() *
                              60000,
                        )
                          .toISOString()
                          .slice(0, 16)
                      : ""
                  }
                />
              </label>
              <label>
                Payment deadline in hours
                <input
                  type="number"
                  name="deadline"
                  min="1"
                  max="720"
                  defaultValue={Number(data.payment_deadline_hours || 48)}
                />
              </label>
              <label>
                Auction mode
                <select
                  name="mode"
                  defaultValue={String(data.auction_mode || "sequential")}
                >
                  {[
                    "sequential",
                    "concurrent",
                    "staggered",
                    "preview",
                    "manual",
                  ].map((m) => (
                    <option key={m}>{m}</option>
                  ))}
                </select>
              </label>
              <label>
                Concurrent lots
                <input
                  type="number"
                  name="slots"
                  min="1"
                  max="100"
                  defaultValue={Number(data.concurrent_lots || 1)}
                />
              </label>
              <label>
                Stagger seconds
                <input
                  type="number"
                  name="stagger"
                  min="1"
                  max="90"
                  defaultValue={Number(data.stagger_seconds || 10)}
                />
              </label>
              <label>
                Auction start (local time)
                <input
                  type="datetime-local"
                  name="starts"
                  defaultValue={
                    typeof data.starts_at === "string"
                      ? new Date(
                          Date.parse(data.starts_at) -
                            new Date(data.starts_at).getTimezoneOffset() *
                              60000,
                        )
                          .toISOString()
                          .slice(0, 16)
                      : ""
                  }
                />
              </label>
              <label>
                <input
                  type="checkbox"
                  name="approval"
                  defaultChecked={Boolean(data.approval_required)}
                />{" "}
                Require bidder approval
              </label>
            </>
          )}
          <Button>Save {tab.toLowerCase()}</Button>
        </form>
      )}
    </>
  );
}

type PickupRow = {
  starts_at: string;
  capacity: number;
  bookings: {
    id: string;
    pass: string;
    collector?: string;
    heavy?: boolean;
    lots: { id: string; number: number; title: string; collected: boolean }[];
  }[];
};
function PickupWindow({
  row,
  onCollect,
}: {
  row: PickupRow;
  onCollect: (pass: string, lot: string) => Promise<void>;
}) {
  const [err, setErr] = useState("");
  return (
    <div className="panel">
      <h3>
        {new Date(row.starts_at).toLocaleString()} · {row.bookings.length}/
        {row.capacity} bookings
      </h3>
      {row.bookings.map((b) => (
        <div key={b.id}>
          <small>
            Pass {b.pass}
            {b.heavy ? " · Heavy pickup" : ""}
            {b.collector ? " · Authorized collector: " + b.collector : ""}
          </small>
          {b.lots?.map((l) => (
            <div className="listRow" key={l.id}>
              <span>
                Lot {l.number} · {l.title}
              </span>
              <button
                className="secondary"
                disabled={l.collected}
                onClick={() => {
                  void onCollect(b.pass, l.id).catch((e) => setErr(String(e)));
                }}
              >
                {l.collected ? "Collected" : "Confirm collection"}
              </button>
            </div>
          ))}
        </div>
      ))}
      {err && <p role="alert">{err}</p>}
    </div>
  );
}

const lotTableFeatures = tableFeatures({});
function LotTable({
  lots,
  onSelect,
}: {
  lots: Lot[];
  onSelect: (id: string) => void;
}) {
  const columns: ColumnDef<typeof lotTableFeatures, Lot>[] = [
    { accessorKey: "number", header: "Lot" },
    {
      accessorKey: "title",
      header: "Item",
      cell: ({ row }) => (
        <button className="textBtn" onClick={() => onSelect(row.original.id)}>
          {row.original.title}
        </button>
      ),
    },
    { accessorKey: "room", header: "Room" },
    { accessorKey: "state", header: "Status" },
    {
      accessorKey: "opening",
      header: "Opening bid",
      cell: ({ row }) => money(row.original.opening),
    },
  ];
  const table = useTable({ data: lots, columns, features: lotTableFeatures });
  return (
    <div className="panel tableWrap">
      <table>
        <thead>
          {table.getHeaderGroups().map((g) => (
            <tr key={g.id}>
              {g.headers.map((h) => (
                <th key={h.id} scope="col">
                  {<table.FlexRender header={h} />}
                </th>
              ))}
            </tr>
          ))}
        </thead>
        <tbody>
          {table.getRowModel().rows.map((r) => (
            <tr key={r.id}>
              {r.getAllCells().map((c) => (
                <td key={c.id}>{<table.FlexRender cell={c} />}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Watchlist() {
  const [items, setItems] = useState<
      { id: string; title: string; number: number; slug: string }[]
    >([]),
    [err, setErr] = useState("");
  useEffect(() => {
    api<typeof items>("/account/watchlist")
      .then(setItems)
      .catch((e) => setErr(String(e)));
  }, []);
  return (
    <>
      <h2>My watchlist</h2>
      {err && <p role="alert">{err}</p>}
      {!items.length && <p>No watched lots.</p>}
      {items.map((l) => (
        <div key={l.id} className="listRow">
          <Link href={"/sale/" + l.slug + "/lot/" + l.number}>{l.title}</Link>
          <Button
            variant="secondary"
            onClick={() => {
              void api("/lots/" + l.id + "/watch", { Watching: false })
                .then(() => setItems((old) => old.filter((x) => x.id !== l.id)))
                .catch((e) => setErr(String(e)));
            }}
          >
            Remove
          </Button>
        </div>
      ))}
    </>
  );
}

function NotificationPanel() {
  const [data, setData] = useState<{
      items: {
        id: string;
        body: string;
        kind: string;
        read_at: string | null;
      }[];
      emailEnabled: boolean;
    } | null>(null),
    [err, setErr] = useState("");
  const load = useCallback(() => {
    api<NonNullable<typeof data>>("/account/notifications")
      .then(setData)
      .catch((e) => setErr(String(e)));
  }, []);
  useEffect(load, [load]);
  return (
    <>
      <h2>Notifications</h2>
      {err && <p role="alert">{err}</p>}
      {data && (
        <>
          <label>
            <input
              type="checkbox"
              checked={data.emailEnabled}
              onChange={(e) => {
                void api("/account/notifications/settings", {
                  EmailEnabled: e.target.checked,
                })
                  .then(load)
                  .catch((e) => setErr(String(e)));
              }}
            />{" "}
            Email notifications
          </label>
          {data.items.length ? (
            data.items.map((n) => (
              <div className="panel" key={n.id}>
                <b>{n.kind}</b>
                <p>{n.body}</p>
                {!n.read_at && (
                  <Button
                    variant="secondary"
                    onClick={() => {
                      void api("/account/notifications/" + n.id + "/read", {})
                        .then(load)
                        .catch((e) => setErr(String(e)));
                    }}
                  >
                    Mark read
                  </Button>
                )}
              </div>
            ))
          ) : (
            <p>No notifications.</p>
          )}
        </>
      )}
    </>
  );
}

function BidderApproval({ estateId }: { estateId: string }) {
  type Bidder = {
    user_id: string;
    email: string;
    paddle: number;
    approved: boolean;
  };
  const [rows, setRows] = useState<Bidder[]>([]),
    [err, setErr] = useState("");
  const load = useCallback(
    () =>
      api<Bidder[]>("/estates/" + estateId + "/bidders")
        .then(setRows)
        .catch((e) => setErr(String(e))),
    [estateId],
  );
  useEffect(() => {
    void load();
  }, [load]);
  return (
    <>
      <h2>Bidder approvals</h2>
      {err && <p role="alert">{err}</p>}
      {rows.length === 0 && <p>No registered bidders.</p>}
      {rows.map((b) => (
        <div className="listRow" key={b.user_id}>
          <span>
            Paddle {b.paddle} · {b.email}
          </span>
          <button
            className="secondary"
            onClick={() => {
              if (confirm("Change bidder approval?"))
                void api("/estates/" + estateId + "/bidders/approval", {
                  User: b.user_id,
                  Approved: !b.approved,
                })
                  .then(load)
                  .catch((e) => setErr(String(e)));
            }}
          >
            {b.approved ? "Revoke" : "Approve"}
          </button>
        </div>
      ))}
    </>
  );
}
type FinancialInvoice = Invoice & {
  payments: { id: string; amount: number }[];
  authorizations: { status: string }[];
  refunds: { amount: number; status: string }[];
};
function InvoiceOperations({
  row,
  onChange,
}: {
  row: FinancialInvoice;
  onChange: () => void;
}) {
  const [err, setErr] = useState("");
  const act = async (path: string, body: unknown) => {
    try {
      await api(path, body);
      setErr("");
      onChange();
    } catch (e) {
      setErr(String(e));
    }
  };
  return (
    <div className="panel">
      <h3>Invoice {row.id.slice(0, 8)}</h3>
      <p>
        {money(row.hammer + row.premium + row.tax)} · {row.status}
      </p>
      <p>
        Hammer {money(row.hammer)} · Premium {money(row.premium)} · Tax{" "}
        {money(row.tax)}
      </p>
      {row.authorizations?.some((a) => a.status === "authorized") && (
        <button
          className="secondary"
          onClick={() => {
            if (confirm("Capture the authorized payment?"))
              void act("/invoices/" + row.id + "/capture", {});
          }}
        >
          Capture authorization
        </button>
      )}
      {row.refunds?.map((r, i) => (
        <p key={i}>
          Refund {money(r.amount)} · {r.status}
        </p>
      ))}
      {row.payments?.map((p) => (
        <form
          className="opsForm"
          key={p.id}
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            if (confirm("Submit refund to the payment provider?"))
              void act("/payments/" + p.id + "/refund", {
                Amount: Math.round(Number(f.get("amount")) * 100),
                Reason: f.get("reason"),
                Key: crypto.randomUUID(),
              });
          }}
        >
          <label>
            Refund amount in USD
            <input
              name="amount"
              type="number"
              min="0.01"
              step="0.01"
              required
            />
          </label>
          <label>
            Reason
            <input name="reason" minLength={3} required />
          </label>
          <Button>Request refund</Button>
        </form>
      ))}
      {err && <p role="alert">{err}</p>}
    </div>
  );
}

function CatalogTools({
  estateId,
  onChange,
}: {
  estateId: string;
  onChange: () => void;
}) {
  const [lots, setLots] = useState<Lot[]>([]),
    [selected, setSelected] = useState<string[]>([]),
    [msg, setMsg] = useState("");
  const load = useCallback(async () => {
    try {
      let all: Lot[] = [];
      for (let offset = 0; ; offset += 200) {
        const page = await api<{ items: Lot[]; total: number }>(
          "/estates/" + estateId + "/catalog?limit=200&offset=" + offset,
        );
        all = all.concat(page.items);
        if (all.length >= page.total || !page.items.length) break;
      }
      setLots(all);
    } catch (e) {
      setMsg(String(e));
    }
  }, [estateId]);
  useEffect(() => {
    void load();
  }, [load]);
  const apply = async (path: string, body: unknown) => {
    try {
      await api("/estates/" + estateId + "/" + path, body);
      setMsg("Catalog updated.");
      setSelected([]);
      await load();
      onChange();
    } catch (e) {
      setMsg(String(e));
    }
  };
  return (
    <>
      <h2>Catalog tools</h2>
      <a
        className="secondary"
        href={"/api/estates/" + estateId + "/catalog.csv"}
      >
        Export CSV
      </a>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          const file = f.get("csv");
          if (file instanceof File)
            void file.text().then((CSV) => apply("catalog-import", { CSV }));
        }}
      >
        <label>
          Import CSV
          <input type="file" name="csv" accept=".csv,text/csv" required />
        </label>
        <small>
          Use the exported column headers. Imported lots receive new sequential
          numbers.
        </small>
        <Button>Import draft lots</Button>
      </form>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          void apply("catalog-bulk", {
            Lots: selected,
            Room: f.get("room"),
            Category: f.get("category"),
          });
        }}
      >
        <h3>Bulk edit</h3>
        <label>
          Room
          <input name="room" />
        </label>
        <label>
          Category
          <input name="category" />
        </label>
        <div style={{ maxHeight: 220, overflow: "auto" }}>
          {lots.map((l) => (
            <label key={l.id}>
              <input
                type="checkbox"
                checked={selected.includes(l.id)}
                onChange={(e) =>
                  setSelected((s) =>
                    e.target.checked
                      ? [...s, l.id]
                      : s.filter((id) => id !== l.id),
                  )
                }
              />{" "}
              {l.number}. {l.title}
            </label>
          ))}
        </div>
        <Button>Update selected lots</Button>
      </form>
      {msg && <p role="status">{msg}</p>}
    </>
  );
}

type BookingInfo = {
  id: string;
  starts_at: string;
  estate_id: string;
  heavy: boolean;
  collector?: string;
};
function BookingActions({
  booking,
  onChange,
}: {
  booking: BookingInfo;
  onChange: () => void;
}) {
  const [windows, setWindows] = useState<Window[] | null>(null),
    [err, setErr] = useState(""),
    [heavy, setHeavy] = useState(booking.heavy);
  const act = async (path: string, body: unknown) => {
    try {
      await api("/account/pickups/" + booking.id + "/" + path, body);
      setWindows(null);
      setErr("");
      onChange();
    } catch (e) {
      setErr(String(e));
    }
  };
  return (
    <>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          void act("collector", { Name: f.get("name") });
        }}
      >
        <label>
          Alternative collector name
          <input
            name="name"
            minLength={2}
            defaultValue={booking.collector || ""}
            required
          />
        </label>
        <Button>Authorize collector</Button>
      </form>
      <button
        className="secondary"
        onClick={() => {
          void api<Window[]>("/estates/" + booking.estate_id + "/windows")
            .then(setWindows)
            .catch((e) => setErr(String(e)));
        }}
      >
        Reschedule pickup
      </button>
      {windows && (
        <>
          <label>
            <input
              type="checkbox"
              checked={heavy}
              onChange={(e) => setHeavy(e.target.checked)}
            />{" "}
            Heavy-item pickup
          </label>
          {windows.map((w) => (
            <button
              className="listRow"
              key={w.id}
              disabled={!w.remaining || (heavy && !w.heavy_remaining)}
              onClick={() => {
                void act("reschedule", { Window: w.id, Heavy: heavy });
              }}
            >
              {new Date(w.starts_at).toLocaleString()} · {w.remaining} spaces
            </button>
          ))}
        </>
      )}
      {err && <p role="alert">{err}</p>}
    </>
  );
}

function DispositionTools({
  estateId,
  onChange,
}: {
  estateId: string;
  onChange: () => void;
}) {
  type RecordRow = {
    id: string;
    lot_id: string;
    number: number;
    title: string;
    method: string;
    completed_at: string | null;
    recipient: string;
    documents?: { id: string; filename: string }[];
  };
  const [records, setRecords] = useState<RecordRow[]>([]),
    [lots, setLots] = useState<Lot[]>([]),
    [selected, setSelected] = useState<string[]>([]),
    [err, setErr] = useState("");
  const load = useCallback(async () => {
    try {
      const [r] = await Promise.all([
        api<RecordRow[]>("/estates/" + estateId + "/dispositions"),
      ]);
      setRecords(r);
      const all: Lot[] = [];
      for (let offset = 0; ; offset += 200) {
        const page = await api<{ items: Lot[]; total: number }>(
          "/estates/" +
            estateId +
            "/catalog?state=UNSOLD&limit=200&offset=" +
            offset,
        );
        all.push(...page.items);
        if (all.length >= page.total || !page.items.length) break;
      }
      setLots(all);
    } catch (e) {
      setErr(String(e));
    }
  }, [estateId]);
  useEffect(() => {
    void load();
  }, [load]);
  const act = async (path: string, body: unknown) => {
    try {
      await api("/estates/" + estateId + "/" + path, body);
      setSelected([]);
      setErr("");
      await load();
      onChange();
    } catch (e) {
      setErr(String(e));
    }
  };
  return (
    <section className="dispositionTools">
      <h3>Unsold inventory disposition</h3>
      {err && <p role="alert">{err}</p>}
      <form
        className="dispositionForm"
        onSubmit={(e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          void act("dispositions", {
            Lots: selected,
            Method: f.get("method"),
            Recipient: f.get("recipient"),
            Notes: f.get("notes"),
            OfferAmount: f.get("offer")
              ? Math.round(Number(f.get("offer")) * 100)
              : null,
          });
        }}
      >
        <label>
          Method
          <select name="method">
            {[
              "donation",
              "buyout",
              "secondary auction",
              "retention",
              "recycling",
              "disposal",
            ].map((m) => (
              <option key={m}>{m}</option>
            ))}
          </select>
        </label>
        <label>
          Recipient or buyer
          <input name="recipient" />
        </label>
        <label>
          Buyout offer in USD
          <input name="offer" type="number" min="0" step="0.01" />
        </label>
        <label>
          Notes
          <input name="notes" />
        </label>
        <div className="dispositionLots">
          {lots
            .filter((l) => !records.some((r) => r.lot_id === l.id))
            .map((l) => (
              <label key={l.id}>
                <input
                  type="checkbox"
                  checked={selected.includes(l.id)}
                  onChange={(e) =>
                    setSelected((old) =>
                      e.target.checked
                        ? [...old, l.id]
                        : old.filter((id) => id !== l.id),
                    )
                  }
                />{" "}
                {l.number}. {l.title}
              </label>
            ))}
        </div>
        <Button disabled={!selected.length}>Route selected lots</Button>
      </form>
      {records.map((r) => (
        <div className="listRow" key={r.id}>
          <span>
            Lot {r.number} · {r.title} · {r.method} {r.recipient}
          </span>
          <button
            className="secondary"
            disabled={!!r.completed_at}
            onClick={() => {
              if (confirm("Confirm disposition completed?"))
                void act("dispositions/" + r.id + "/complete", {});
            }}
          >
            {r.completed_at ? "Completed" : "Mark complete"}
          </button>
          {r.documents?.map((d) => (
            <a
              key={d.id}
              className="secondary"
              href={"/api/estates/" + estateId + "/documents/" + d.id}
            >
              {d.filename}
            </a>
          ))}
          <label>
            Attach PDF
            <input
              type="file"
              accept="application/pdf"
              onChange={(e) => {
                const file = e.target.files?.[0];
                if (!file) return;
                const body = new FormData();
                body.set("document", file);
                void fetch(
                  "/api/estates/" +
                    estateId +
                    "/dispositions/" +
                    r.id +
                    "/documents",
                  { method: "POST", body },
                )
                  .then(async (res) => {
                    if (!res.ok) throw Error("Document upload failed");
                    await load();
                  })
                  .catch((error) => setErr(String(error)));
              }}
            />
          </label>
        </div>
      ))}
    </section>
  );
}

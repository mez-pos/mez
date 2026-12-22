// The wizard's last step (setup-wizard.md, ADR-269, ADR-271): where a second
// device opens mez, as an address in large type and a QR code for its camera,
// and a code to pair it. The owner is signed in, so the pairing code is the
// one the back office's Devices screen would make.
//
// One code to scan for each network this computer is on, its address by
// number, which every device opens (ADR-748): a second code beside it, for
// the name the server answers for, was the one scanned by the tablets that
// cannot open a name. The name, mez.local, is said in words under it: it
// outlives an address change (SET-1). Where no number is known the name's
// code is the one there is. The way on is the menu, which a new venue does
// not have yet (SET-6).

import { ArrowRightIcon } from "lucide-react";
import { Fragment, useEffect, useRef, useState } from "react";
import type { ApiClient } from "../../api";
import type { AddressesResponse, PairingCodeResponse } from "../../api-types";
import { Button } from "../../ui";
import { cx } from "../../ui/cx";
import { focusButton } from "../../ui/focus";
import { CardChoice } from "./fields";
import { reveal } from "./reveal";
import { containerNoAddressWords, containerNoNameWords, schemeOf } from "./system";
import {
  addressPieces,
  codeError,
  makeCode,
  namedPlaceFor,
  placesFor,
  secondDevice,
  secondDevices,
  serverAddresses,
  svgSrc,
  typed,
  untilWords,
  type Place,
} from "./ready-logic";
import { stroke } from "../../ui/stroke";
import { onePress } from "./one-press";

interface ReadyStepProps {
  api: ApiClient;
  /** The venue's zone, as it was just made: a code's expiry is said on its clock. */
  timezone: string;
  /** On to the back office's menu: the way on for a venue with none. */
  onMenu: () => void;
  /** Straight to the till. */
  onTill: () => void;
}

export function ReadyStep({ api, timezone, onMenu, onTill }: ReadyStepProps) {
  const [found, setFound] = useState<AddressesResponse | null>(null);
  const [kind, setKind] = useState<string>(secondDevices[0]?.kind ?? "terminal");
  const [code, setCode] = useState<PairingCodeResponse | null>(null);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const device = secondDevice(kind);
  // The code, with how long it works, or why there is none, comes into view and takes the focus its
  // button let fall, as the test page's answer does (SET-30, SET-20).
  const answer = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!busy && (code !== null || problem !== null)) reveal(answer.current);
  }, [code, problem, busy]);

  useEffect(() => {
    let live = true;
    void serverAddresses(api).then((answer) => {
      if (live) setFound(answer);
    });
    return () => {
      live = false;
    };
  }, [api]);

  const choose = (next: string) => {
    setKind(next);
    // A code pairs the kind it was made for: the one on screen is not for this.
    setCode(null);
    setProblem(null);
  };

  const show = async () => {
    setBusy(true);
    setProblem(null);
    try {
      setCode(await makeCode(api, device));
    } catch (err) {
      setProblem(codeError(err, window.location.host));
    } finally {
      setBusy(false);
    }
  };

  const named = namedPlaceFor(found?.named ?? [], kind);
  const { main, others } = placesFor(found?.addresses ?? [], kind);
  const port = window.location.port || "80";
  // Listening on this computer alone, mez is opened by a browser here and by nothing else: no
  // name, no number, and no "find its IP address", which would open nothing (SET-19).
  const alone = found?.this_computer_only === true;
  // In a container the one address is the one mez was told, and there is no name (ADR-741).
  const container = found?.container === true;

  return (
    <div className="flex flex-1 flex-col">
      <h2 className="text-title leading-tight font-title">Add another device</h2>
      {/* Listening on this computer alone, what can be added is another window here: said so throughout (SET-31). */}
      <p className="mt-1 max-w-2xl text-base text-fg-2">
        {alone
          ? "mez listens on this computer alone, so a device is added in another browser window here: the kitchen display on a second screen, say. Do these three things in it. You can also do it any time later, in the back office under Devices."
          : "To add a tablet, a kitchen screen or a laptop now, do these three things on it. You can also do it any time later, in the back office under Devices."}
      </p>

      <div className="mt-5 flex flex-col gap-6">
        <CardChoice
          label="1. What is it?"
          value={kind}
          onChange={choose}
          options={secondDevices.map((d) => ({ value: d.kind, label: d.label, blurb: d.blurb }))}
          min="14rem"
        />

        <div className="flex flex-col gap-2">
          <p className="text-base font-semibold">
            {alone ? "2. In that window, open this address" : "2. On that device, connect to this network, then scan this or open the address"}
          </p>
          {found === null && <p className="text-base text-fg-2">Finding this computer&rsquo;s address</p>}
          {alone && (
            <>
              <PlaceBand place={{ url: `${window.location.origin}${device.path}`, svg: "", adapter: "" }} named={false} />
              <p className="rounded border border-line bg-sunken px-4 py-3 text-base text-fg-2">
                A tablet or another computer cannot open mez, by name or by number, while it listens on this computer alone. To add one, set listen_addr to :
                {port} in mez&rsquo;s config.toml, start mez again, and pair it in the back office under Devices.
              </p>
            </>
          )}
          {named && main.length === 0 && (
            <>
              <PlaceBand place={named} named={false} />
              <p className="text-sm text-fg-3">
                By name, on an iPhone, iPad, Mac, Windows PC or Android 12 and later. The name stays the same when this computer&rsquo;s address changes.
              </p>
            </>
          )}
          {found !== null && !alone && container && main.length === 0 && (
            <p className="rounded border border-line bg-sunken px-4 py-3 text-base text-fg-2">
              {containerNoAddressWords(window.location.port, device.path, schemeOf(window.location.protocol))}
            </p>
          )}
          {found !== null && !alone && !container && main.length === 0 && (
            <p className="rounded border border-line bg-sunken px-4 py-3 text-base text-fg-2">
              {named ? "An older Android tablet cannot open the name. " : "mez could not tell its own address on this network. "}
              On this computer, open Windows&rsquo; network settings to find its IP address, and open that address on the other device, followed by :{port}
              {device.path}.
            </p>
          )}
          {main.length > 1 && (
            <p className="text-sm text-fg-2">This computer is on more than one network. Use the address for the network the other device is on.</p>
          )}
          {main.map((place) => (
            <PlaceBand key={place.url} place={place} named={main.length > 1} />
          ))}
          {named && main.length > 0 && (
            <p className="text-sm text-fg-3">
              Or by name, typed on an iPhone, iPad, Mac, Windows PC or Android 12 and later: <span className="font-semibold text-fg-2">{typed(named.url)}</span>
              . The name stays the same when this computer&rsquo;s address changes.
            </p>
          )}
          {others.length > 0 && (
            <p className="text-sm text-fg-3">
              This computer also has virtual network adapters (
              {others.map((p, i) => (
                <span key={p.url}>
                  {i > 0 && ", "}
                  {p.adapter ? `${p.adapter}: ` : ""}
                  <span>{typed(p.url)}</span>
                </span>
              ))}
              ). A tablet is not normally on those.
            </p>
          )}
          {container && main.length > 0 && <p className="text-sm text-fg-3">Both must be on the same network. {containerNoNameWords}</p>}
          {!container && (named || main.length > 0) && (
            <p className="text-sm text-fg-3">
              Both must be on the same network. If it does not open, Windows may be treating this network as Public: set it to Private in Windows&rsquo; network
              settings.
            </p>
          )}
        </div>

        <div className="flex flex-col gap-1.5">
          <p className="text-base font-semibold">3. Enter this code there</p>
          {!code && (
            <div className="flex flex-wrap items-center gap-3">
              <Button disabled={busy} onClick={onePress(() => void show())}>
                {busy ? "Making a code" : "Show a pairing code"}
              </Button>
              <p className="text-sm text-fg-3">
                {alone
                  ? "A code lasts 10 minutes, so make it when that window is open."
                  : "A code lasts 10 minutes, so make it when the device is in your hand."}
              </p>
            </div>
          )}
          {(code || problem) && (
            <div ref={answer} tabIndex={-1} className={cx("flex flex-col gap-1.5 rounded-card", focusButton)}>
              {code && (
                <>
                  {/* Said a character at a time: a name on a plain paragraph is not reliably read out. */}
                  <p className="rounded-card bg-sunken px-5 py-4 text-total font-semibold tracking-[.12em] md:text-display">
                    <span aria-hidden="true">{code.code}</span>
                    <span className="sr-only">Pairing code {code.code.split("").join(" ")}</span>
                  </p>
                  <p role="status" className="text-sm text-fg-3">
                    For one {device.one}. It works once, {untilWords(code.expires_at, timezone)}. More codes are made in the back office, under Devices.
                  </p>
                </>
              )}
              {problem && (
                <p role="alert" className="text-base text-danger">
                  {problem}
                </p>
              )}
            </div>
          )}
        </div>
      </div>

      <div className="mt-auto flex flex-wrap items-center gap-3 pt-6">
        <p className="text-sm text-fg-3">Next, your menu: the till sells what is on it.</p>
        <div className="ml-auto flex flex-wrap gap-3">
          {code && (
            <Button disabled={busy} onClick={onePress(() => void show())}>
              Another code
            </Button>
          )}
          <Button onClick={onePress(onTill)}>Go to the till</Button>
          <Button variant="primary" className="min-w-44" onClick={onePress(onMenu)}>
            Add your menu
            <ArrowRightIcon aria-hidden="true" size={18} strokeWidth={stroke.bold} />
          </Button>
        </div>
      </div>
    </div>
  );
}

/**
 * One place to open mez: the code to scan beside the address to type. `named`
 * says which network it is on, for a computer on more than one. The code sits
 * on white whatever the surface: a camera reads dark on light.
 */
function PlaceBand({ place, named }: { place: Place; named: boolean }) {
  const address = typed(place.url);
  return (
    <div className="flex flex-wrap items-center gap-5 rounded-card bg-sunken px-5 py-4">
      {place.svg && <img src={svgSrc(place.svg)} alt={`QR code for ${address}`} width={132} height={132} className="size-33 shrink-0 rounded" />}
      {/* At least 12rem beside the code, or under it: at 390 a 100px column broke the address in words (SET-37). */}
      <div className="min-w-48 flex-1">
        {named && place.adapter && <p className="text-meta font-semibold uppercase text-fg-3">On {place.adapter}</p>}
        {/* Broken after a colon or a slash, never inside a word (SET-32); anywhere only if a piece is wider than the line. */}
        <p className="text-total font-semibold [overflow-wrap:anywhere] xl:text-display">
          {addressPieces(address).map((piece, i) => (
            <Fragment key={i}>
              {i > 0 && <wbr />}
              {piece}
            </Fragment>
          ))}
        </p>
      </div>
    </div>
  );
}

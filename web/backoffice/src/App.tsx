// The back office's routes, under /backoffice. Sign-in is the same staff PIN
// as the terminal, on a device paired as a back office (ADR-056).
//
// Fetched in parts (Phase 19 Task 18c4c, ADR-486; TECH-29), as the till is
// (ADR-408): the boot carries the shell, the sign-in screens and the
// dashboard, the screen most visits open on; every other screen is fetched
// when first opened, and all of them once the first screen is up and the
// browser idle, so the next one opened draws at once and an update of mez
// under an open page cannot take it away. A screen still on its way leaves
// the shell standing with a quiet line; one that cannot be fetched says so
// in its route's boundary, with Try again.

import { Suspense, useEffect } from "react";
import { Redirect, Route, Router, Switch, useLocation } from "wouter";
import { Gate } from "../../shared/auth/Gate";
import { lazyScreen, warm } from "../../shared/lazy-screen";
import { RouteBoundary } from "../../shared/RouteBoundary";
import { LockScreen } from "../../shared/screens/LockScreen";
import { PairScreen } from "../../shared/screens/PairScreen";
import { Splash } from "../../shared/screens/Splash";
import { Dashboard } from "./dashboard/Dashboard";
import { ReportRangeProvider } from "./sales/report-range";
import { BackOfficeShell } from "./shell/BackOfficeShell";
import { section } from "./shell/nav-logic";
import { ScreenLoading } from "./shell/ScreenLoading";
import { SectionGate } from "./shell/SectionGate";

const MenuScreen = lazyScreen("MenuScreen", () => import("./menu/MenuScreen").then((m) => m.MenuScreen));
const AuditScreen = lazyScreen("AuditScreen", () => import("./audit/AuditScreen").then((m) => m.AuditScreen));
const SalesScreen = lazyScreen("SalesScreen", () => import("./sales/SalesScreen").then((m) => m.SalesScreen));
const ItemsScreen = lazyScreen("ItemsScreen", () => import("./sales/ItemsScreen").then((m) => m.ItemsScreen));
const StaffScreen = lazyScreen("StaffScreen", () => import("./sales/StaffScreen").then((m) => m.StaffScreen));
const PeopleScreen = lazyScreen("PeopleScreen", () => import("./people/PeopleScreen").then((m) => m.PeopleScreen));
const StockScreen = lazyScreen("StockScreen", () => import("./stock/StockScreen").then((m) => m.StockScreen));
const SettingsScreen = lazyScreen("SettingsScreen", () => import("./settings/SettingsScreen").then((m) => m.SettingsScreen));
const DevicesScreen = lazyScreen("DevicesScreen", () => import("./devices/DevicesScreen").then((m) => m.DevicesScreen));
const PrintersScreen = lazyScreen("PrintersScreen", () => import("./printers/PrintersScreen").then((m) => m.PrintersScreen));
const ZReportsScreen = lazyScreen("ZReportsScreen", () => import("./reports/ZReportsScreen").then((m) => m.ZReportsScreen));
// The report and its exports as one, so the report never waits on a second fetch for its foot.
const ReportRoute = lazyScreen("ReportRoute", () => import("./reports/ReportRoute").then((m) => m.ReportRoute));
const TipsScreen = lazyScreen("TipsScreen", () => import("./tips/TipsScreen").then((m) => m.TipsScreen));
const FloorScreen = lazyScreen("FloorScreen", () => import("./floor/FloorScreen").then((m) => m.FloorScreen));

/** Every screen fetched apart, warmed once the first screen is up. */
const screens = [
  MenuScreen,
  AuditScreen,
  SalesScreen,
  ItemsScreen,
  StaffScreen,
  PeopleScreen,
  StockScreen,
  SettingsScreen,
  DevicesScreen,
  PrintersScreen,
  ZReportsScreen,
  ReportRoute,
  TipsScreen,
  FloorScreen,
];

export function App() {
  return (
    // Matches the mount in web/web.go and the Vite base.
    <Router base="/backoffice">
      <Gate splash={<Splash />}>
        {/* A screen with no shell around it fails as a page; one inside the shell, below, as a region (TECH-8). */}
        <RouteBoundary size="page">
          <Switch>
            <Route path="/pair">
              <PairScreen app="backoffice" />
            </Route>
            <Route path="/lock">
              <LockScreen backOffice />
            </Route>
            <Route>
              <BackOfficeShell>
                {/* Above the routes, so the days picked on one report are the days on the next. */}
                <ReportRangeProvider>
                  <RouteBoundary>
                    <SignedInRoutes />
                  </RouteBoundary>
                </ReportRangeProvider>
              </BackOfficeShell>
            </Route>
          </Switch>
        </RouteBoundary>
      </Gate>
    </Router>
  );
}

/** Every screen inside the shell, each behind the permission its section needs. */
function SignedInRoutes() {
  // Signed in and the first screen drawn: the rest are fetched while the browser is idle.
  useEffect(() => warm(screens), []);
  return (
    <Suspense fallback={<ScreenLoading />}>
      <Routes />
    </Suspense>
  );
}

function Routes() {
  return (
    <Switch>
      <Route path="/menu">
        <SectionGate id="menu">
          <MenuScreen />
        </SectionGate>
      </Route>
      <Route path="/audit">
        <SectionGate id="audit">
          <AuditScreen />
        </SectionGate>
      </Route>
      <Route path="/sales/items">
        <SectionGate id="sales">
          <ItemsScreen />
        </SectionGate>
      </Route>
      <Route path="/sales/staff">
        <SectionGate id="sales">
          <StaffScreen />
        </SectionGate>
      </Route>
      <Route path="/sales">
        <SectionGate id="sales">
          <SalesScreen />
        </SectionGate>
      </Route>
      <Route path="/people">
        <SectionGate id="people">
          <PeopleScreen />
        </SectionGate>
      </Route>
      <Route path="/stock">
        <SectionGate id="stock">
          <StockScreen />
        </SectionGate>
      </Route>
      <Route path="/settings">
        <Redirect to="/settings/venue" replace />
      </Route>
      <Route path="/settings/:section">
        {(params) => (
          <SectionGate id="settings">
            <SettingsScreen path={`/settings/${params.section}`} />
          </SectionGate>
        )}
      </Route>
      <Route path="/devices">
        <SectionGate id="devices">
          <DevicesScreen />
        </SectionGate>
      </Route>
      <Route path="/printers">
        <SectionGate id="printers">
          <PrintersScreen />
        </SectionGate>
      </Route>
      <Route path="/reports/:number">
        {(params) => (
          <SectionGate id="zreports">
            <ReportRoute number={Number(params.number)} />
          </SectionGate>
        )}
      </Route>
      <Route path="/shifts/:id/tips">
        {(params) => (
          <SectionGate id="zreports">
            <TipsRoute id={Number(params.id)} />
          </SectionGate>
        )}
      </Route>
      <Route path="/reports">
        <SectionGate id="zreports">
          <ZReportsScreen />
        </SectionGate>
      </Route>
      <Route path="/floor">
        <SectionGate id="floor">
          <FloorScreen />
        </SectionGate>
      </Route>
      <Route path="/">
        <Dashboard />
      </Route>
      <Route>
        <Redirect to="/" replace />
      </Route>
    </Switch>
  );
}

/** A shift's tips by the id in its path. */
function TipsRoute({ id }: { id: number }) {
  const [, navigate] = useLocation();
  if (!Number.isSafeInteger(id) || id < 1) return <Redirect to="/reports" replace />;
  // The Z-reports section, where the shift is: the browser's history from a
  // direct link would leave the app.
  return <TipsScreen shiftId={id} onBack={() => navigate(section("zreports").path)} />;
}

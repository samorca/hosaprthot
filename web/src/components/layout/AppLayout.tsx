import {
  useCallback,
  useEffect,
  useState,
} from "react";

import {
  Outlet,
} from "react-router-dom";

import {
  Header,
} from "@/components/layout/Header";

import {
  AccountMenu,
} from "@/components/layout/AccountMenu";

import {
  Sidebar,
} from "@/components/layout/Sidebar";

import {
  getSidebarCollapsed,
  setSidebarCollapsed,
} from "@/lib/storage";

export function AppLayout() {
  const [
    sidebarCollapsed,
    setSidebarCollapsedState,
  ] = useState(
    getSidebarCollapsed,
  );

  const [
    mobileNavigationOpen,
    setMobileNavigationOpen,
  ] = useState(false);

  const toggleSidebar =
    useCallback(() => {
      setSidebarCollapsedState(
        (current) => {
          const next =
            !current;

          setSidebarCollapsed(
            next,
          );

          return next;
        },
      );
    }, []);

  const openMobileNavigation =
    useCallback(() => {
      setMobileNavigationOpen(
        true,
      );
    }, []);

  const closeMobileNavigation =
    useCallback(() => {
      setMobileNavigationOpen(
        false,
      );
    }, []);

  useEffect(() => {
    if (!mobileNavigationOpen) {
      return;
    }

    const handleEscape = (
      event: KeyboardEvent,
    ) => {
      if (
        event.key === "Escape"
      ) {
        closeMobileNavigation();
      }
    };

    document.addEventListener(
      "keydown",
      handleEscape,
    );

    const previousOverflow =
      document.body.style.overflow;

    document.body.style.overflow =
      "hidden";

    return () => {
      document.removeEventListener(
        "keydown",
        handleEscape,
      );

      document.body.style.overflow =
        previousOverflow;
    };
  }, [
    mobileNavigationOpen,
    closeMobileNavigation,
  ]);

  const classes = [
    "app-layout",

    sidebarCollapsed
      ? "app-layout--sidebar-collapsed"
      : "",

    mobileNavigationOpen
      ? "app-layout--mobile-navigation-open"
      : "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div className={classes}>
      <a
        className="skip-link"
        href="#main-content"
      >
        Skip to main content
      </a>

      <Sidebar
        collapsed={
          sidebarCollapsed
        }
        mobileOpen={
          mobileNavigationOpen
        }
        onToggleCollapse={
          toggleSidebar
        }
        onNavigate={
          closeMobileNavigation
        }
      />

      {mobileNavigationOpen ? (
        <button
          type="button"
          className="app-layout__backdrop"
          aria-label="Close navigation"
          onClick={
            closeMobileNavigation
          }
        />
      ) : null}

      <div className="app-layout__workspace">
        <Header
          account={<AccountMenu />}
          sidebarCollapsed={
            sidebarCollapsed
          }
          onToggleSidebar={
            toggleSidebar
          }
          onOpenMobileNavigation={
            openMobileNavigation
          }
        />

        <main
          id="main-content"
          className="app-layout__main"
          tabIndex={-1}
        >
          <div className="app-layout__content">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  );
}

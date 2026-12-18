import {
  useEffect,
  useState,
} from "react";

import {
  Link,
  NavLink,
  useLocation,
  useParams,
} from "react-router-dom";

import {
  publicBranchPath,
  resolvePropertySlug,
} from "@/features/public/routing";

interface NavigationItem {
  label: string;

  to: string;

  end?: boolean;
}

const NAVIGATION_ITEMS:
  readonly NavigationItem[] = [
    {
      label: "Home",
      to: "/",
      end: true,
    },
    {
      label: "Rooms & Suites",
      to: "/rooms",
    },
    {
      label: "Dining",
      to: "/menu",
    },
    {
      label: "About",
      to: "/about",
    },
    {
      label: "Contact",
      to: "/contact",
    },
  ];

export function PublicHeader() {
  const location =
    useLocation();
  const params = useParams<{ propertySlug?: string }>();
  const propertySlug = resolvePropertySlug(
    params.propertySlug,
    new URLSearchParams(location.search),
  );

  const [
    mobileOpen,
    setMobileOpen,
  ] = useState(false);

  /**
   * Public route changes should always close the mobile navigation.
   */
  useEffect(() => {
    setMobileOpen(false);
  }, [location.pathname]);

  /**
   * Prevent the page behind the mobile menu from scrolling.
   */
  useEffect(() => {
    if (!mobileOpen) {
      return;
    }

    const previous =
      document.body.style
        .overflow;

    document.body.style.overflow =
      "hidden";

    const handleKeyDown = (
      event: KeyboardEvent,
    ) => {
      if (
        event.key === "Escape"
      ) {
        setMobileOpen(
          false,
        );
      }
    };

    document.addEventListener(
      "keydown",
      handleKeyDown,
    );

    return () => {
      document.body.style.overflow =
        previous;

      document.removeEventListener(
        "keydown",
        handleKeyDown,
      );
    };
  }, [mobileOpen]);

  return (
    <>
      <a
        href="#main-content"
        className="public-skip-link"
      >
        Skip to content
      </a>

      <header className="public-header">
        <div className="public-container public-header__inner">
          <PublicBrand propertySlug={propertySlug} />

          <nav
            className="public-header__nav"
            aria-label="Main navigation"
          >
            {NAVIGATION_ITEMS.map(
              (item) => (
                <PublicNavLink
                  key={item.to}
                  item={item}
                  propertySlug={propertySlug}
                />
              ),
            )}
          </nav>

          <div className="public-header__actions">
            <Link
              to="/login"
              className="public-header__staff-link"
            >
              Staff login
            </Link>

            <Link
              to={publicBranchPath("/availability", propertySlug)}
              className="public-button public-button--primary public-header__book-button"
            >
              Book your stay
            </Link>

            <button
              type="button"
              className="public-header__menu-button"
              aria-label={
                mobileOpen
                  ? "Close navigation"
                  : "Open navigation"
              }
              aria-expanded={
                mobileOpen
              }
              aria-controls="public-mobile-navigation"
              onClick={() => {
                setMobileOpen(
                  (current) =>
                    !current,
                );
              }}
            >
              {mobileOpen ? (
                <CloseIcon />
              ) : (
                <MenuIcon />
              )}
            </button>
          </div>
        </div>
      </header>

      {mobileOpen ? (
        <MobileNavigation
          onClose={() => {
            setMobileOpen(
              false,
            );
          }}
          propertySlug={propertySlug}
        />
      ) : null}
    </>
  );
}

function PublicBrand({ propertySlug }: { propertySlug?: string }) {
  return (
    <Link
      to={publicBranchPath("/", propertySlug)}
      className="public-brand"
      aria-label="Gold Crown Intl Hotel & Hospitality home"
    >
      <span
        className="public-brand__mark"
        aria-hidden="true"
      >
        <CrownIcon />
      </span>

      <span className="public-brand__copy">
        <strong className="public-brand__name">
          Gold Crown Intl
        </strong>

        <span className="public-brand__descriptor">
          Hotel & Hospitality
        </span>
      </span>
    </Link>
  );
}

function PublicNavLink({
  item,
  propertySlug,
}: {
  item: NavigationItem;
  propertySlug?: string;
}) {
  return (
    <NavLink
      to={publicBranchPath(item.to, propertySlug)}
      end={item.end}
      className={({
        isActive,
      }) =>
        [
          "public-header__nav-link",

          isActive
            ? "public-header__nav-link--active"
            : "",
        ]
          .filter(Boolean)
          .join(" ")
      }
    >
      {item.label}
    </NavLink>
  );
}

function MobileNavigation({
  onClose,
  propertySlug,
}: {
  onClose: () => void;
  propertySlug?: string;
}) {
  return (
    <div
      className="public-mobile-nav"
      role="dialog"
      aria-modal="true"
      aria-label="Navigation"
    >
      <button
        type="button"
        className="public-mobile-nav__backdrop"
        aria-label="Close navigation"
        onClick={
          onClose
        }
      />

      <div
        id="public-mobile-navigation"
        className="public-mobile-nav__panel"
      >
        <div className="public-mobile-nav__brand">
          <PublicBrand propertySlug={propertySlug} />
        </div>

        <nav
          className="public-mobile-nav__links"
          aria-label="Mobile navigation"
        >
          {NAVIGATION_ITEMS.map(
            (item) => (
              <NavLink
                key={item.to}
                to={publicBranchPath(item.to, propertySlug)}
                end={item.end}
                className={({
                  isActive,
                }) =>
                  [
                    "public-mobile-nav__link",

                    isActive
                      ? "public-mobile-nav__link--active"
                      : "",
                  ]
                    .filter(
                      Boolean,
                    )
                    .join(" ")
                }
              >
                {item.label}
              </NavLink>
            ),
          )}
        </nav>

        <div className="public-mobile-nav__actions">
          <Link
            to={publicBranchPath("/availability", propertySlug)}
            className="public-button public-button--primary"
          >
            Book your stay
          </Link>

          <Link
            to="/login"
            className="public-button public-button--outline"
          >
            Staff login
          </Link>
        </div>
      </div>
    </div>
  );
}

function CrownIcon() {
  return (
    <svg
      width="28"
      height="28"
      viewBox="0 0 28 28"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M4 9.25L9.4 13L14 6L18.6 13L24 9.25L21.8 20H6.2L4 9.25Z"
        fill="currentColor"
      />

      <path
        d="M7 22H21"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  );
}

function MenuIcon() {
  return (
    <svg
      width="22"
      height="22"
      viewBox="0 0 22 22"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M3 6H19M3 11H19M3 16H19"
        stroke="currentColor"
        strokeWidth="1.75"
        strokeLinecap="round"
      />
    </svg>
  );
}

function CloseIcon() {
  return (
    <svg
      width="22"
      height="22"
      viewBox="0 0 22 22"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M5 5L17 17M17 5L5 17"
        stroke="currentColor"
        strokeWidth="1.75"
        strokeLinecap="round"
      />
    </svg>
  );
}

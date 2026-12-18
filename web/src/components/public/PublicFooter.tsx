import {
  Link,
  useLocation,
  useParams,
} from "react-router-dom";

import {
  publicBranchPath,
  resolvePropertySlug,
} from "@/features/public/routing";

const CURRENT_YEAR =
  new Date().getFullYear();

const EXPLORE_LINKS = [
  {
    label: "Home",
    to: "/",
  },
  {
    label: "Rooms & Suites",
    to: "/rooms",
  },
  {
    label: "Dining menu",
    to: "/menu",
  },
  {
    label: "Check availability",
    to: "/availability",
  },
  {
    label: "Book your stay",
    to: "/book",
  },
] as const;

const HOTEL_LINKS = [
  {
    label: "About Gold Crown Intl",
    to: "/about",
  },
  {
    label: "Contact us",
    to: "/contact",
  },
] as const;

export function PublicFooter() {
  const location = useLocation();
  const params = useParams<{ propertySlug?: string }>();
  const propertySlug = resolvePropertySlug(
    params.propertySlug,
    new URLSearchParams(location.search),
  );

  return (
    <footer className="public-footer">
      <div className="public-container">
        <div className="public-footer__main">
          <div className="public-footer__brand-column">
            <FooterBrand propertySlug={propertySlug} />

            <p className="public-footer__description">
              Thoughtful hospitality, comfortable stays, and refined spaces
              designed around the guest experience.
            </p>

            <Link
              to={publicBranchPath("/availability", propertySlug)}
              className="public-button public-button--primary public-footer__booking-button"
            >
              Book your stay
            </Link>
          </div>

          <FooterNavigation
            title="Explore"
            links={EXPLORE_LINKS}
            propertySlug={propertySlug}
          />

          <FooterNavigation
            title="Gold Crown Intl"
            links={HOTEL_LINKS}
            propertySlug={propertySlug}
          />

          <div className="public-footer__column">
            <h2 className="public-footer__heading">
              Stay with us
            </h2>

            <p className="public-footer__column-copy">
              Have a question about your stay, rooms, availability, or an
              existing booking?
            </p>

            <Link
              to={publicBranchPath("/contact", propertySlug)}
              className="public-footer__contact-link"
            >
              Contact our team
              <ArrowIcon />
            </Link>

            <Link
              to={publicBranchPath("/availability", propertySlug)}
              className="public-footer__contact-link"
            >
              Check availability
              <ArrowIcon />
            </Link>
          </div>
        </div>

        <div className="public-footer__divider" />

        <div className="public-footer__bottom">
          <div className="public-footer__copyright">
            © {CURRENT_YEAR} Gold Crown Intl. All rights reserved.
          </div>

          <div className="public-footer__bottom-links">
            <Link
              to="/contact"
              className="public-footer__bottom-link"
            >
              Contact
            </Link>

            <Link
              to="/login"
              className="public-footer__bottom-link"
            >
              Staff login
            </Link>
          </div>
        </div>
      </div>
    </footer>
  );
}

function FooterBrand({ propertySlug }: { propertySlug?: string }) {
  return (
    <Link
      to={publicBranchPath("/", propertySlug)}
      className="public-footer__brand"
      aria-label="Gold Crown Intl Hotel & Hospitality home"
    >
      <span
        className="public-footer__brand-mark"
        aria-hidden="true"
      >
        <CrownIcon />
      </span>

      <span className="public-footer__brand-copy">
        <strong>
          Gold Crown Intl
        </strong>

        <span>
          Hotel & Hospitality
        </span>
      </span>
    </Link>
  );
}

function FooterNavigation({
  title,
  links,
  propertySlug,
}: {
  title: string;

  links:
    readonly {
      label: string;
      to: string;
    }[];
  propertySlug?: string;
}) {
  return (
    <nav
      className="public-footer__column"
      aria-label={title}
    >
      <h2 className="public-footer__heading">
        {title}
      </h2>

      <ul className="public-footer__links">
        {links.map(
          (link) => (
            <li key={link.to}>
              <Link
                to={publicBranchPath(link.to, propertySlug)}
                className="public-footer__link"
              >
                {link.label}
              </Link>
            </li>
          ),
        )}
      </ul>
    </nav>
  );
}

function CrownIcon() {
  return (
    <svg
      width="32"
      height="32"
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

function ArrowIcon() {
  return (
    <svg
      width="15"
      height="15"
      viewBox="0 0 16 16"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M3 8H13M9 4L13 8L9 12"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}

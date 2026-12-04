import { useTranslation } from "react-i18next";
import { Link, Outlet } from "react-router";
import LanguageSwitcher from "./LanguageSwitcher";

export default function Layout() {
  const { t } = useTranslation();
  return (
    <>
      <header>
        <nav aria-label="Main">
          <Link to="/">{t("nav.home")}</Link> · <Link to="/login">{t("nav.login")}</Link> ·{" "}
          <Link to="/dashboard">{t("nav.dashboard")}</Link>
        </nav>
        <LanguageSwitcher />
      </header>
      <main>
        <Outlet />
      </main>
    </>
  );
}

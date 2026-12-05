import { Suspense } from "react";
import { useTranslation } from "react-i18next";
import { NavLink, Outlet } from "react-router";

import { PageLoader } from "@/components/PageLoader";
import { QuiltBlock } from "@/components/QuiltBlock";
import { DemoControls } from "@/features/demo";
import { usePath } from "@/features/path";
import { ROUTER_CONSTANTS } from "@/constants/routerConstants";
import { cn } from "@/lib/utils";

/** The frame of every page: the name of the app and the two places to go. */
export function MainLayout() {
  const { t } = useTranslation();
  const { hasPath } = usePath();

  const links = [
    { to: ROUTER_CONSTANTS.PATH.HOME, label: t("nav.path") },
    { to: ROUTER_CONSTANTS.PROFILE.HOME, label: t("nav.profile") },
  ];

  return (
    <div className="min-h-screen">
      <header className="flex min-h-16 flex-wrap items-center gap-x-8 gap-y-1 border-b-2 border-dashed border-cream/20 px-6 sm:px-8">
        <div className="flex items-center gap-3">
          <QuiltBlock name="" fabric="amber" size={36} rounds={2} showGlyph={false} />
          <span className="font-display text-[23px] font-extrabold">{t("app.name")}</span>
        </div>

        {hasPath ? (
          <nav aria-label={t("nav.label")} className="flex gap-2">
            {links.map((link) => (
              <NavLink
                key={link.to}
                to={link.to}
                end
                className={({ isActive }) =>
                  cn(
                    "flex h-11 items-center border-b-[3px] border-dashed px-3 font-bold",
                    isActive
                      ? "border-gold text-cream"
                      : "border-transparent text-mist hover:text-cream",
                  )
                }
              >
                {link.label}
              </NavLink>
            ))}
          </nav>
        ) : (
          <span className="text-[15px] font-semibold text-mist">{t("nav.setup")}</span>
        )}

        <div className="ms-auto">
          <DemoControls />
        </div>
      </header>

      <Suspense fallback={<PageLoader />}>
        <Outlet />
      </Suspense>
    </div>
  );
}

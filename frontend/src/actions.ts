import { Browser } from "@wailsio/runtime";
import * as AppService from "../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import type { ImageSettings } from "../bindings/github.com/alan22333/inkdesk/internal/settings/models";
import i18n from "./i18n";
import { applyAppearance } from "./lib/appearance";
import { errorInfo, localizeError } from "./lib/errors";
import { useApp } from "./store";

export async function bootstrap(): Promise<void> {
  const st = useApp.getState();
  try {
    const settings = await AppService.GetSettings();
    st.setSettings(settings);
    applyAppearance(settings.appearance);
    if (settings.language && settings.language !== i18n.language) {
      await i18n.changeLanguage(settings.language);
    }
  } catch {
    // Settings are optional; defaults work fine.
  }
  try {
    const site = await AppService.CurrentSite();
    if (site) useApp.getState().setSite(site);
  } catch {
    // Nothing restored; the welcome screen takes over.
  }
  useApp.getState().setBooted(true);
  // Best-effort update check: never blocks startup and stays silent offline.
  void AppService.LatestRelease()
    .then((rel) => {
      if (rel?.newer && rel.url) {
        useApp.getState().toast(
          "info",
          i18n.t("update.available", { version: rel.version }),
          i18n.t("update.current", { version: rel.current }),
          {
            label: i18n.t("update.view"),
            run: () => {
              void Browser.OpenURL(rel.url);
            },
          }
        );
      }
    })
    .catch(() => {});
}

export async function openSitePath(path: string): Promise<boolean> {
  try {
    const info = await AppService.OpenSite(path);
    useApp.getState().setSite(info);
    useApp.getState().go("posts");
    return true;
  } catch (e) {
    showError(e);
    return false;
  }
}

export async function openSampleSite(language: string): Promise<boolean> {
  try {
    const info = await AppService.CreateSampleSite(language);
    useApp.getState().setSite(info);
    useApp.getState().go("posts");
    return true;
  } catch (e) {
    showError(e);
    return false;
  }
}

export async function openSiteAs(engineID: string): Promise<boolean> {
  try {
    const dir = await AppService.PickFolder();
    if (!dir) return false;
    const info = await AppService.OpenSiteAs(dir, engineID);
    useApp.getState().setSite(info);
    useApp.getState().go("posts");
    return true;
  } catch (e) {
    showError(e);
    return false;
  }
}

export async function pickAndOpenSite(): Promise<boolean> {
  try {
    const dir = await AppService.PickFolder();
    if (!dir) return false;
    return await openSitePath(dir);
  } catch (e) {
    showError(e);
    return false;
  }
}

export async function closeSite(): Promise<void> {
  try {
    await AppService.CloseSite();
  } catch {
    // Closing is best-effort; the UI forgets the site either way.
  }
  useApp.getState().setSite(null);
}

export async function updateSettings(
  img: ImageSettings,
  language: string,
  appearance: string
): Promise<void> {
  await AppService.UpdateSettings(img, language, appearance);
  const settings = await AppService.GetSettings();
  useApp.getState().setSettings(settings);
  applyAppearance(settings.appearance);
  await i18n.changeLanguage(settings.language || "zh");
}

export function showError(e: unknown): void {
  const info = localizeError(errorInfo(e), i18n.t.bind(i18n), i18n.language || "zh");
  useApp.getState().toast("error", info.message, info.hint || undefined);
}

"use client";

import Link from "next/link";
import { AUTO_PR_VISIBLE, planAtLeast } from "@/lib/plans";
import { useCallback, useEffect, useMemo, useState } from "react";
import { ApiRequestError, api } from "@/lib/api";
import {
  AUTOPR_MODEL_CATALOG,
  OFF_LIMIT_PRESETS,
  REPO_PLATFORMS,
  autoprModelLabel,
  platformOwner,
  repoCounter,
  repoLimitReached,
  repoPlatformLabel,
  repositoriesSubtitle,
  type AutoprModelOption,
  type ProjectRepo,
  type RepoCodeEntry,
  type RepoPlatform,
  type ReposResponse,
} from "@/lib/repos";

// S-13 v2 Repositories (ho9Yy, dmcSk), Add repository (DMYRO), downgrade (vZyTd).

type GitHubRepoOption = { full_name: string; default_branch: string };

export function RepositoriesSection({
  projectId,
  projectName,
  installationId,
  accountLogin,
  gitlabConnected = false,
  gitlabUsername = "",
  addRequest = 0,
}: {
  projectId: string;
  projectName: string;
  installationId: number;
  accountLogin: string;
  gitlabConnected?: boolean;
  gitlabUsername?: string;
  /** Bumped by the page (e.g. right after the GitHub App install) to open Add repository. */
  addRequest?: number;
}) {
  const [data, setData] = useState<ReposResponse | null>(null);
  const [error, setError] = useState("");
  const [adding, setAdding] = useState(false);
  const [choosing, setChoosing] = useState(false);
  const [menuFor, setMenuFor] = useState<string | null>(null);
  const [briefRepo, setBriefRepo] = useState<ProjectRepo | null>(null);

  const load = useCallback(async () => {
    if (!projectId) return;
    try {
      setData(await api<ReposResponse>(`/api/projects/${projectId}/repos`));
      setError("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load repositories");
    }
  }, [projectId]);

  useEffect(() => {
    void load();
  }, [load, installationId]);

  useEffect(() => {
    if (addRequest > 0 && (installationId || gitlabConnected)) setAdding(true);
  }, [addRequest, installationId, gitlabConnected]);

  if (!data) {
    return error ? <p className="font-ds-ui text-sm text-[#DA314A]">{error}</p> : null;
  }

  const { used, limit } = data.usage;
  const full = repoLimitReached(used, limit);
  const overLimit = limit > 0 && used > limit;
  const activeCount = data.repos.filter((r) => !r.routing_paused).length;

  async function toggleCrossRead() {
    try {
      setData(
        await api<ReposResponse>(`/api/projects/${projectId}/repos/settings`, {
          method: "PATCH",
          body: JSON.stringify({ allow_cross_repo_read: !data?.allow_cross_repo_read }),
        }),
      );
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save");
    }
  }

  async function makeFallback(repo: ProjectRepo) {
    setMenuFor(null);
    try {
      await api(`/api/projects/${projectId}/repos/${repo.id}`, {
        method: "PATCH",
        body: JSON.stringify({ is_fallback: true }),
      });
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save");
    }
  }

  async function removeRepo(repo: ProjectRepo) {
    setMenuFor(null);
    const msg = repo.is_fallback
      ? `Remove ${repo.full_name}? It is the fallback, so platforms with no repo will have nowhere to go until you pick a new fallback.`
      : `Remove ${repo.full_name}? Its tickets stay, with no repo until you pick one.`;
    if (!window.confirm(msg)) return;
    try {
      await api(`/api/projects/${projectId}/repos/${repo.id}`, { method: "DELETE" });
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not remove");
    }
  }

  return (
    <section data-tour="integrations-repos" className="flex flex-col gap-3">
      <h2 className="font-ds-ui text-xs font-medium text-[#A3A3A3]">Repositories</h2>
      <div
        data-pencil-name="Repositories"
        className="overflow-hidden rounded-xl border border-[#17171714] bg-white"
      >
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#17171714] px-5 py-4">
          <div className="min-w-0">
            <div className="font-ds-sans text-[15px] font-semibold text-[#171717]">Repositories</div>
            <p className="mt-0.5 font-ds-ui text-[12.5px] text-[#737373]">
              {repositoriesSubtitle(data.plan, used, limit)}
            </p>
          </div>
          <div className="flex items-center gap-3">
            <span className="font-ds-mono text-[12px] text-[#737373]">{repoCounter(used, limit)}</span>
            <button
              type="button"
              disabled={full || (!installationId && !gitlabConnected)}
              title={!installationId && !gitlabConnected ? "Connect GitHub App or GitLab first" : undefined}
              onClick={() => setAdding(true)}
              className="inline-flex h-8 cursor-pointer items-center rounded-md bg-[#171717] px-3 font-ds-sans text-[13px] font-medium text-white disabled:cursor-not-allowed disabled:opacity-40"
            >
              + Add repository
            </button>
          </div>
        </div>

        {overLimit && (
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#F59E0B33] bg-[#FFFBEB] px-5 py-3 font-ds-ui text-[12.5px] text-[#92400E]">
            <span>
              {projectName} has {used} repos, more than your plan includes. {activeCount} keep routing.
            </span>
            <button
              type="button"
              onClick={() => setChoosing(true)}
              className="cursor-pointer font-medium underline"
            >
              Choose repos to keep routing
            </button>
          </div>
        )}

        {data.repos.length === 0 ? (
          <p className="px-5 py-6 font-ds-ui text-[13px] text-[#737373]">
            {installationId || gitlabConnected
              ? "No repos yet. Add one so reports reach the right codebase."
              : "Connect GitHub App or GitLab below, then add the repos this project ships from."}
          </p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[720px] border-collapse">
              <thead>
                <tr className="bg-[#FAFAFA] text-left font-ds-ui text-[11px] font-medium text-[#A3A3A3]">
                  <th className="px-5 py-2 font-medium">Repository</th>
                  <th className="px-3 py-2 font-medium">Platforms and paths</th>
                  <th className="px-3 py-2 font-medium">
                    AI Context & Guardrails
                    {!AUTO_PR_VISIBLE && (
                      <span className="ml-1.5 font-ds-mono text-[10px] font-normal text-[#A3A3A3]">MCP + Auto PR</span>
                    )}
                  </th>
                  <th className="px-3 py-2 font-medium">Branch</th>
                  <th className="px-3 py-2 font-medium">Routing</th>
                  <th className="w-10 px-3 py-2" />
                </tr>
              </thead>
              <tbody>
                {data.repos.map((repo) => (
                  <tr
                    key={repo.id}
                    data-pencil-name={repo.full_name}
                    className={`border-t border-[#17171714] align-top ${repo.routing_paused ? "opacity-60" : ""}`}
                  >
                    <td className="px-5 py-3">
                      <div className="flex items-center gap-2.5">
                        {repo.provider === "gitlab" ? <GitLabMark /> : <GitHubMark />}
                        <div className="min-w-0">
                          <div className="truncate font-ds-mono text-[12.5px] text-[#171717]">
                            {repo.full_name}
                          </div>
                          <div className="font-ds-ui text-[11px] text-[#A3A3A3]">
                            {repo.provider === "gitlab" ? "GitLab" : "GitHub App"} · {repo.account_login || repo.full_name.split("/")[0]}
                          </div>
                        </div>
                      </div>
                    </td>
                    <td className="px-3 py-3">
                      <div className="flex flex-wrap gap-1.5">
                        {repo.routes.length === 0 ? (
                          <span className="font-ds-ui text-[12px] text-[#A3A3A3]">
                            {repo.is_fallback ? "Everything without a repo" : "No platforms"}
                          </span>
                        ) : (
                          repo.routes.map((rt) => (
                            <span
                              key={rt.platform}
                              className="inline-flex items-center gap-1.5 rounded-md border border-[#1717171F] bg-[#FAFAFA] px-2 py-0.5 font-ds-ui text-[11.5px] text-[#171717]"
                            >
                              <PlatformIcon platform={rt.platform} />
                              {repoPlatformLabel(rt.platform)}
                              {rt.path && (
                                <span className="font-ds-mono text-[11px] text-[#A3A3A3]">{rt.path}</span>
                              )}
                            </span>
                          ))
                        )}
                      </div>
                    </td>
                    <td className="px-3 py-3">
                      <div className="flex flex-col items-start gap-1">
                        <div className="flex flex-wrap items-center gap-1.5">
                          {repo.brief_confirmed ? (
                            <span className="inline-flex items-center gap-1 rounded-md bg-[#F0FDF4] px-2 py-0.5 font-ds-ui text-[11px] font-medium text-[#16A34A]">
                              ✓ Brief confirmed
                            </span>
                          ) : repo.app_summary ? (
                            <span className="inline-flex items-center gap-1 rounded-md bg-[#FFFBEB] px-2 py-0.5 font-ds-ui text-[11px] font-medium text-[#B45309]">
                              Draft ready to review
                            </span>
                          ) : (
                            <span className="inline-flex items-center gap-1 rounded-md bg-[#F5F5F5] px-2 py-0.5 font-ds-ui text-[11px] text-[#737373]">
                              Not configured
                            </span>
                          )}
                          {(repo.indexed_files_count ?? 0) > 0 && (
                            <span className="font-ds-mono text-[11px] text-[#737373]">
                              {repo.indexed_files_count} files indexed
                            </span>
                          )}
                          {repo.preferred_model && repo.preferred_model !== "auto" && (
                            <span className="rounded bg-[#F5F5F5] px-1.5 py-0.5 font-ds-mono text-[10.5px] text-[#171717]">
                              {autoprModelLabel(repo.preferred_model)}
                            </span>
                          )}
                        </div>
                        <button
                          type="button"
                          onClick={() => setBriefRepo(repo)}
                          className="cursor-pointer font-ds-ui text-[12px] font-medium text-[#171717] underline hover:text-[#525252]"
                        >
                          {repo.brief_confirmed ? "Edit App Brief & Guardrails" : "Review App Brief & Guardrails"}
                        </button>
                      </div>
                    </td>
                    <td className="px-3 py-3 font-ds-mono text-[12px] text-[#737373]">
                      {repo.default_branch}
                    </td>
                    <td className="px-3 py-3">
                      {repo.routing_paused ? (
                        <span className="rounded-md bg-[#F5F5F5] px-1.5 py-0.5 font-ds-ui text-[11px] text-[#A3A3A3]">
                          Paused
                        </span>
                      ) : repo.is_fallback ? (
                        <span className="rounded-md bg-[#EFF6FF] px-1.5 py-0.5 font-ds-ui text-[11px] font-medium text-[#266DF0]">
                          Fallback
                        </span>
                      ) : (
                        <span className="font-ds-ui text-[12px] text-[#737373]">Platform</span>
                      )}
                    </td>
                    <td className="relative px-3 py-3 text-right">
                      <button
                        type="button"
                        aria-label={`Actions for ${repo.full_name}`}
                        onClick={() => setMenuFor(menuFor === repo.id ? null : repo.id)}
                        className="cursor-pointer rounded px-1.5 font-ds-ui text-[15px] text-[#737373] hover:bg-[#F5F5F5]"
                      >
                        ⋯
                      </button>
                      {menuFor === repo.id && (
                        <div className="absolute right-3 top-9 z-10 flex w-48 flex-col rounded-lg border border-[#1717171F] bg-white py-1 text-left shadow-[0_8px_24px_#1717171A]">
                          <button
                            type="button"
                            onClick={() => {
                              setMenuFor(null);
                              setBriefRepo(repo);
                            }}
                            className="cursor-pointer px-3 py-1.5 text-left font-ds-ui text-[12.5px] text-[#171717] hover:bg-[#FAFAFA]"
                          >
                            App Brief & Guardrails
                          </button>
                          {!repo.is_fallback && (
                            <button
                              type="button"
                              onClick={() => void makeFallback(repo)}
                              className="cursor-pointer px-3 py-1.5 text-left font-ds-ui text-[12.5px] text-[#171717] hover:bg-[#FAFAFA]"
                            >
                              Use as fallback
                            </button>
                          )}
                          <button
                            type="button"
                            onClick={() => void removeRepo(repo)}
                            className="cursor-pointer px-3 py-1.5 text-left font-ds-ui text-[12.5px] text-[#DA314A] hover:bg-[#FEF2F2]"
                          >
                            Remove repository
                          </button>
                        </div>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        <label
          data-pencil-name="Read Access"
          className={`flex items-start gap-3 border-t border-[#17171714] px-5 py-4 ${
            AUTO_PR_VISIBLE ? "cursor-pointer" : "cursor-not-allowed opacity-60"
          }`}
        >
          <input
            type="checkbox"
            role="switch"
            className="mt-0.5 h-4 w-7 cursor-pointer accent-[#171717] disabled:cursor-not-allowed"
            checked={AUTO_PR_VISIBLE && data.allow_cross_repo_read}
            disabled={!AUTO_PR_VISIBLE}
            onChange={() => void toggleCrossRead()}
          />
          <span>
            <span className="block font-ds-ui text-[13px] font-medium text-[#171717]">
              Let auto PR agents read other repos in this project
              {!AUTO_PR_VISIBLE && (
                <span className="ml-2 font-ds-mono text-[10px] font-normal text-[#A3A3A3]">Soon</span>
              )}
            </span>
            <span className="block font-ds-ui text-[12px] text-[#737373]">
              {AUTO_PR_VISIBLE
                ? "Gives the runner read-only context, like your backend. Write access is always limited to the ticket\u2019s repo."
                : "Auto PR is coming soon. This setting turns on with it."}
            </span>
          </span>
        </label>
      </div>
      {full && data.plan !== "studio" && data.plan !== "business" && (
        <Link
          href="/app/settings/billing"
          className="w-fit font-ds-ui text-[12px] text-[#737373] underline"
        >
          See plans
        </Link>
      )}
      {error && <p className="font-ds-ui text-[12.5px] text-[#DA314A]">{error}</p>}

      {adding && (
        <AddRepositoryModal
          projectId={projectId}
          installationId={installationId}
          accountLogin={accountLogin}
          gitlabConnected={gitlabConnected}
          gitlabUsername={gitlabUsername}
          data={data}
          onClose={() => setAdding(false)}
          onAdded={async () => {
            setAdding(false);
            await load();
          }}
        />
      )}
      {choosing && (
        <KeepReposModal
          projectId={projectId}
          projectName={projectName}
          data={data}
          onClose={() => setChoosing(false)}
          onSaved={(next) => {
            setData(next);
            setChoosing(false);
          }}
        />
      )}
      {briefRepo && (
        <RepoBriefModal
          projectId={projectId}
          plan={data.plan}
          models={data.models || AUTOPR_MODEL_CATALOG}
          repo={briefRepo}
          onClose={() => setBriefRepo(null)}
          onSaved={async () => {
            setBriefRepo(null);
            await load();
          }}
        />
      )}
    </section>
  );
}

function RepoBriefModal({
  projectId,
  plan,
  models,
  repo,
  onClose,
  onSaved,
}: {
  projectId: string;
  plan: string;
  models: AutoprModelOption[];
  repo: ProjectRepo;
  onClose: () => void;
  onSaved: () => Promise<void>;
}) {
  const [appSummary, setAppSummary] = useState(repo.app_summary || "");
  const [businessRules, setBusinessRules] = useState(repo.business_rules || "");
  const [selectedBranch, setSelectedBranch] = useState(repo.default_branch || "main");
  const [availableBranches, setAvailableBranches] = useState<string[]>([repo.default_branch || "main", "dev", "main"]);
  const [preferredModel, setPreferredModel] = useState(repo.preferred_model || "auto");
  const [offLimits, setOffLimits] = useState<Set<string>>(
    () => new Set(repo.off_limits && repo.off_limits.length > 0 ? repo.off_limits : ["billing", "migrations", "auth", "secrets"]),
  );
  const [customOffLimits, setCustomOffLimits] = useState(repo.custom_off_limits || "");
  const [verifyCommand, setVerifyCommand] = useState(repo.verify_command || "");
  const [techStack, setTechStack] = useState<string[]>(repo.tech_stack || []);
  const [indexedCount, setIndexedCount] = useState<number>(repo.indexed_files_count ?? 0);
  const [entries, setEntries] = useState<RepoCodeEntry[]>([]);
  const [searchQuery, setSearchQuery] = useState("");
  const [noteTitle, setNoteTitle] = useState("");
  const [noteRoute, setNoteRoute] = useState("");
  const [noteSummary, setNoteSummary] = useState("");
  const [addingNote, setAddingNote] = useState(false);
  const [showAdvanced, setShowAdvanced] = useState(Boolean(repo.custom_off_limits));
  const [scanning, setScanning] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const loadIndex = useCallback(
    async (q = "") => {
      try {
        const qs = q.trim() ? `?q=${encodeURIComponent(q.trim())}` : "";
        const res = await api<{ repo: ProjectRepo; entries: RepoCodeEntry[] }>(
          `/api/projects/${projectId}/repos/${repo.id}/index${qs}`,
        );
        setEntries(res.entries || []);
        setIndexedCount(res.repo.indexed_files_count ?? (res.entries || []).length);
        if (res.repo.tech_stack?.length) setTechStack(res.repo.tech_stack);
      } catch {
        // Non-fatal on initial load
      }
    },
    [projectId, repo.id],
  );

  useEffect(() => {
    void loadIndex();
    api<{ branches: string[]; default_branch: string }>(`/api/projects/${projectId}/repos/${repo.id}/branches`)
      .then((res) => {
        if (res.branches?.length) setAvailableBranches(res.branches);
        if (res.default_branch) setSelectedBranch(res.default_branch);
      })
      .catch(() => undefined);
  }, [loadIndex, projectId, repo.id]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") onClose();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  async function rescanRepo() {
    setScanning(true);
    setError("");
    try {
      const res = await api<{ repo: ProjectRepo; entries: RepoCodeEntry[] }>(
        `/api/projects/${projectId}/repos/${repo.id}/index`,
        { method: "POST", body: JSON.stringify({}) },
      );
      if (!appSummary.trim() && res.repo.app_summary) setAppSummary(res.repo.app_summary);
      if (!businessRules.trim() && res.repo.business_rules) setBusinessRules(res.repo.business_rules);
      if (!verifyCommand.trim() && res.repo.verify_command) setVerifyCommand(res.repo.verify_command);
      if (res.repo.tech_stack?.length) setTechStack(res.repo.tech_stack);
      setIndexedCount(res.repo.indexed_files_count ?? (res.entries || []).length);
      setEntries(res.entries || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not scan repository");
    } finally {
      setScanning(false);
    }
  }

  function toggleOffLimit(id: string) {
    setOffLimits((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  async function addKnowledgeNote() {
    if (!noteTitle.trim() || !noteSummary.trim()) return;
    setAddingNote(true);
    setError("");
    try {
      await api<{ entry: RepoCodeEntry }>(`/api/projects/${projectId}/repos/${repo.id}/knowledge`, {
        method: "POST",
        body: JSON.stringify({
          title: noteTitle.trim(),
          route_pattern: noteRoute.trim(),
          summary: noteSummary.trim(),
        }),
      });
      setNoteTitle("");
      setNoteRoute("");
      setNoteSummary("");
      await loadIndex(searchQuery);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not add knowledge note");
    } finally {
      setAddingNote(false);
    }
  }

  async function removeKnowledgeNote(entryId: string) {
    try {
      await api(`/api/projects/${projectId}/repos/${repo.id}/knowledge/${entryId}`, {
        method: "DELETE",
      });
      await loadIndex(searchQuery);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not delete knowledge note");
    }
  }

  async function saveBrief() {
    setSaving(true);
    setError("");
    try {
      if (selectedBranch.trim() && selectedBranch.trim() !== repo.default_branch) {
        await api(`/api/projects/${projectId}/repos/${repo.id}`, {
          method: "PATCH",
          body: JSON.stringify({ default_branch: selectedBranch.trim() }),
        });
      }
      await api(`/api/projects/${projectId}/repos/${repo.id}/brief`, {
        method: "PATCH",
        body: JSON.stringify({
          app_summary: appSummary.trim(),
          business_rules: businessRules.trim(),
          off_limits: Array.from(offLimits),
          custom_off_limits: customOffLimits.trim(),
          verify_command: verifyCommand.trim(),
          preferred_model: preferredModel,
          brief_confirmed: true,
        }),
      });
      await onSaved();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save App Brief");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0A0A0A66] p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="repo-brief-title"
        className="flex max-h-[92vh] w-full max-w-[640px] flex-col overflow-hidden rounded-2xl bg-white shadow-[0_24px_64px_#17171740]"
      >
        <div className="flex items-start justify-between gap-4 border-b border-[#17171714] px-6 py-5">
          <div>
            <div className="flex items-center gap-2">
              <h3 id="repo-brief-title" className="font-ds-sans text-[17px] font-semibold text-[#171717]">
                App Brief & AI Guardrails
              </h3>
              <span className="rounded-md bg-[#F5F5F5] px-2 py-0.5 font-ds-mono text-[11px] text-[#171717]">
                {repo.full_name}
              </span>
            </div>
            <p className="mt-1 font-ds-ui text-[13px] text-[#737373]">
              {AUTO_PR_VISIBLE
                ? "We scanned your repository and pre-filled this brief in plain English. Confirm or tweak it so Auto PR and MCP agents understand your app and never touch sensitive areas."
                : "We scanned your repository and pre-filled this brief in plain English. Confirm or tweak it so your MCP coding agent (and Auto PR when it launches) understands your app and respects your guardrails."}
            </p>
          </div>
          <button type="button" aria-label="Close" onClick={onClose} className="cursor-pointer text-[#737373]">
            ✕
          </button>
        </div>

        <div className="flex flex-col gap-5 overflow-y-auto px-6 py-5">
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-[#17171714] bg-[#FAFAFA] px-4 py-3">
            <div className="flex flex-col gap-0.5">
              <div className="flex items-center gap-2">
                <span className="font-ds-ui text-[12.5px] font-medium text-[#171717]">
                  Codebase Vector & Route Map
                </span>
                <span className="rounded-full bg-[#F0FDF4] px-2 py-0.5 font-ds-mono text-[11px] font-medium text-[#16A34A]">
                  {indexedCount} files indexed
                </span>
              </div>
              <div className="font-ds-ui text-[11.5px] text-[#737373]">
                {techStack.length > 0 ? `Detected stack: ${techStack.join(", ")}` : "Auto-detected routes, components, and services"}
              </div>
            </div>
            <button
              type="button"
              disabled={scanning}
              onClick={() => void rescanRepo()}
              className="h-8 cursor-pointer rounded-md border border-[#1717171F] bg-white px-3 font-ds-sans text-[12.5px] font-medium text-[#171717] hover:bg-[#F5F5F5] disabled:opacity-50"
            >
              {scanning ? "Scanning…" : "Rescan codebase"}
            </button>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-[#17171714] bg-white px-4 py-3">
            <div className="flex flex-col gap-0.5">
              <span className="font-ds-ui text-[12.5px] font-medium text-[#171717]">
                Source branch & Git Flow target
              </span>
              <span className="font-ds-ui text-[11.5px] text-[#737373]">
                The AI reads the latest code from this branch and creates a Git Flow branch (e.g.{" "}
                <code className="font-ds-mono text-[11px]">fix/ticket-slug</code> or{" "}
                <code className="font-ds-mono text-[11px]">feat/ticket-slug</code>) into it.
              </span>
            </div>
            <div className="flex items-center gap-2">
              <select
                aria-label="Source branch"
                value={selectedBranch}
                onChange={(e) => setSelectedBranch(e.target.value)}
                className="h-8 rounded-md border border-[#1717171F] bg-[#FAFAFA] px-2.5 font-ds-mono text-[12px] text-[#171717] outline-none"
              >
                {Array.from(new Set([...availableBranches, selectedBranch])).map((b) => (
                  <option key={b} value={b}>
                    {b}
                  </option>
                ))}
              </select>
              <input
                value={selectedBranch}
                onChange={(e) => setSelectedBranch(e.target.value)}
                placeholder="Custom branch"
                className="h-8 w-28 rounded-md border border-[#1717171F] px-2 font-ds-mono text-[12px] text-[#171717] outline-none"
              />
            </div>
          </div>

          <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between gap-2">
              <div>
                <div className="font-ds-ui text-[12.5px] font-medium text-[#171717]">
                  AI Model for Auto PR Runs
                </div>
                <div className="font-ds-ui text-[11.5px] text-[#737373]">
                  Indie includes Fast & Balanced models (Haiku, Sonnet, Gemini Flash, GPT-4.1 Mini). Studio & Business
                  unlock Deep Reasoning (Claude Opus, Fable, o3, Gemini Pro).
                </div>
              </div>
              {!planAtLeast(plan, "studio") && (
                <Link
                  href="/app/settings/billing"
                  onClick={onClose}
                  className="shrink-0 rounded-md bg-[#F5F5F5] px-2.5 py-1 font-ds-ui text-[11.5px] font-medium text-[#171717] no-underline hover:bg-[#EAEAEA]"
                >
                  Unlock Opus & Fable →
                </Link>
              )}
            </div>
            <div className="grid gap-2 sm:grid-cols-2">
              {models.map((m) => {
                const locked = !planAtLeast(plan, m.min_plan);
                const selected = preferredModel === m.id;
                return (
                  <label
                    key={m.id}
                    className={`flex items-start justify-between gap-2 rounded-lg border p-2.5 ${
                      locked
                        ? "cursor-not-allowed border-[#17171714] bg-[#FAFAFA] opacity-65"
                        : selected
                          ? "cursor-pointer border-[#171717] bg-[#FAFAFA]"
                          : "cursor-pointer border-[#1717171F] bg-white hover:bg-[#FAFAFA]"
                    }`}
                  >
                    <div className="flex items-start gap-2">
                      <input
                        type="radio"
                        name="preferred_model"
                        disabled={locked}
                        checked={selected}
                        onChange={() => setPreferredModel(m.id)}
                        className="mt-0.5 accent-[#171717]"
                      />
                      <span className="flex flex-col">
                        <span className="font-ds-ui text-[12.5px] font-medium text-[#171717]">{m.label}</span>
                        <span className="font-ds-ui text-[11px] text-[#737373]">{m.subtitle}</span>
                      </span>
                    </div>
                    {locked && (
                      <span className="shrink-0 rounded bg-[#171717] px-1.5 py-0.5 font-ds-ui text-[10px] font-medium text-white">
                        Studio+
                      </span>
                    )}
                  </label>
                );
              })}
            </div>
          </div>

          <label className="flex flex-col gap-1.5">
            <span className="font-ds-ui text-[12.5px] font-medium text-[#171717]">
              1. What does this app do? (Plain English)
            </span>
            <span className="font-ds-ui text-[11.5px] text-[#737373]">
              Helps the AI understand your product so it fixes bugs in context instead of guessing.
            </span>
            <textarea
              rows={2}
              value={appSummary}
              onChange={(e) => setAppSummary(e.target.value)}
              placeholder="e.g. A personal budgeting app where users track expenses and manage recurring subscriptions."
              className="rounded-lg border border-[#1717171F] px-3 py-2 font-ds-ui text-[13px] text-[#171717] outline-none focus:border-[#171717]"
            />
          </label>

          <label className="flex flex-col gap-1.5">
            <span className="font-ds-ui text-[12.5px] font-medium text-[#171717]">
              2. Key product rules the AI must always follow
            </span>
            <span className="font-ds-ui text-[11.5px] text-[#737373]">
              Write rules like you would explain them to a new teammate—no coding jargon needed.
            </span>
            <textarea
              rows={3}
              value={businessRules}
              onChange={(e) => setBusinessRules(e.target.value)}
              placeholder="e.g. Never remove confirmation dialogs before deleting data. Free plan users cannot export CSVs."
              className="rounded-lg border border-[#1717171F] px-3 py-2 font-ds-ui text-[13px] text-[#171717] outline-none focus:border-[#171717]"
            />
          </label>

          <div className="flex flex-col gap-2">
            <div>
              <div className="font-ds-ui text-[12.5px] font-medium text-[#171717]">
                3. Off-limits areas (AI will never edit these)
              </div>
              <div className="font-ds-ui text-[11.5px] text-[#737373]">
                Keep critical areas checked so Auto PR never modifies payments, security, or database migrations.
              </div>
            </div>
            <div className="grid gap-2 sm:grid-cols-2">
              {OFF_LIMIT_PRESETS.map((preset) => {
                const active = offLimits.has(preset.id);
                return (
                  <label
                    key={preset.id}
                    className={`flex cursor-pointer items-start gap-2.5 rounded-lg border p-2.5 ${
                      active ? "border-[#171717] bg-[#FAFAFA]" : "border-[#1717171F] bg-white"
                    }`}
                  >
                    <input
                      type="checkbox"
                      checked={active}
                      onChange={() => toggleOffLimit(preset.id)}
                      className="mt-0.5 accent-[#171717]"
                    />
                    <span className="flex flex-col">
                      <span className="font-ds-ui text-[12.5px] font-medium text-[#171717]">{preset.label}</span>
                      <span className="font-ds-ui text-[11px] text-[#737373]">{preset.description}</span>
                    </span>
                  </label>
                );
              })}
            </div>
          </div>

          <div className="flex flex-col gap-2.5">
            <div>
              <div className="font-ds-ui text-[12.5px] font-medium text-[#171717]">
                4. Teach the AI extra knowledge about specific screens or features (optional)
              </div>
              <div className="font-ds-ui text-[11.5px] text-[#737373]">
                Add plain-English notes stored directly in the vector index (and kept across rescans) so the AI knows
                how specific pages or flows work.
              </div>
            </div>

            {entries.filter((e) => e.source === "user").length > 0 && (
              <div className="flex flex-col divide-y divide-[#17171714] rounded-lg border border-[#1717171F] bg-[#FAFAFA]">
                {entries
                  .filter((e) => e.source === "user")
                  .map((note) => (
                    <div key={note.id} className="flex items-start justify-between gap-3 px-3 py-2.5">
                      <div className="min-w-0">
                        <div className="flex items-center gap-2">
                          <span className="font-ds-ui text-[12.5px] font-medium text-[#171717]">
                            {note.symbols?.[0] || note.file_path}
                          </span>
                          {note.route_pattern && (
                            <span className="rounded bg-white px-1.5 py-0.5 font-ds-mono text-[10.5px] text-[#737373]">
                              {note.route_pattern}
                            </span>
                          )}
                        </div>
                        <p className="mt-0.5 font-ds-ui text-[12px] text-[#525252]">{note.summary}</p>
                      </div>
                      <button
                        type="button"
                        onClick={() => void removeKnowledgeNote(note.id)}
                        className="shrink-0 cursor-pointer font-ds-ui text-[11.5px] text-[#737373] hover:text-[#DA314A]"
                      >
                        Remove
                      </button>
                    </div>
                  ))}
              </div>
            )}

            <div className="flex flex-col gap-2 rounded-lg border border-[#1717171F] bg-white p-3">
              <div className="grid gap-2 sm:grid-cols-2">
                <input
                  value={noteTitle}
                  onChange={(e) => setNoteTitle(e.target.value)}
                  placeholder="Feature or screen name (e.g. Checkout Modal)"
                  className="rounded-md border border-[#1717171F] px-2.5 py-1.5 font-ds-ui text-[12.5px] outline-none"
                />
                <input
                  value={noteRoute}
                  onChange={(e) => setNoteRoute(e.target.value)}
                  placeholder="Page URL path (optional, e.g. /pricing)"
                  className="rounded-md border border-[#1717171F] px-2.5 py-1.5 font-ds-mono text-[12px] outline-none"
                />
              </div>
              <div className="flex gap-2">
                <input
                  value={noteSummary}
                  onChange={(e) => setNoteSummary(e.target.value)}
                  placeholder="Explain how it works (e.g. Discount codes are validated on blur before payment)"
                  className="flex-1 rounded-md border border-[#1717171F] px-2.5 py-1.5 font-ds-ui text-[12.5px] outline-none"
                />
                <button
                  type="button"
                  disabled={addingNote || !noteTitle.trim() || !noteSummary.trim()}
                  onClick={() => void addKnowledgeNote()}
                  className="h-8 shrink-0 cursor-pointer rounded-md border border-[#1717171F] bg-[#FAFAFA] px-3 font-ds-sans text-[12px] font-medium text-[#171717] hover:bg-[#F0F0F0] disabled:cursor-not-allowed disabled:opacity-40"
                >
                  {addingNote ? "Adding…" : "+ Add knowledge"}
                </button>
              </div>
            </div>
          </div>

          <div className="flex flex-col gap-2 border-t border-[#17171714] pt-3">
            <button
              type="button"
              onClick={() => setShowAdvanced((v) => !v)}
              className="w-fit cursor-pointer font-ds-ui text-[12px] font-medium text-[#737373] underline hover:text-[#171717]"
            >
              {showAdvanced ? "Hide technical & vector index preview" : "Show technical settings & vector index preview"}
            </button>

            {showAdvanced && (
              <div className="mt-2 flex flex-col gap-4 rounded-xl border border-[#17171714] bg-[#FAFAFA] p-4">
                <label className="flex flex-col gap-1">
                  <span className="font-ds-ui text-[12px] font-medium text-[#171717]">
                    Custom protected folders or file names (optional)
                  </span>
                  <input
                    value={customOffLimits}
                    onChange={(e) => setCustomOffLimits(e.target.value)}
                    placeholder="e.g. internal/crypto, legacy-checkout"
                    className="rounded-md border border-[#1717171F] bg-white px-3 py-1.5 font-ds-mono text-[12px] outline-none"
                  />
                </label>

                <label className="flex flex-col gap-1">
                  <span className="font-ds-ui text-[12px] font-medium text-[#171717]">
                    Automated self-check command (runs before any PR is opened)
                  </span>
                  <input
                    value={verifyCommand}
                    onChange={(e) => setVerifyCommand(e.target.value)}
                    placeholder="e.g. pnpm test && pnpm build"
                    className="rounded-md border border-[#1717171F] bg-white px-3 py-1.5 font-ds-mono text-[12px] outline-none"
                  />
                </label>

                <div className="flex flex-col gap-2">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-ds-ui text-[12px] font-medium text-[#171717]">
                      Test how a bug report matches your indexed code
                    </span>
                  </div>
                  <div className="flex gap-2">
                    <input
                      value={searchQuery}
                      onChange={(e) => setSearchQuery(e.target.value)}
                      placeholder="Type a sample bug, e.g. 'billing page button' or '/settings/billing'"
                      className="flex-1 rounded-md border border-[#1717171F] bg-white px-3 py-1.5 font-ds-ui text-[12px] outline-none"
                    />
                    <button
                      type="button"
                      onClick={() => void loadIndex(searchQuery)}
                      className="h-8 cursor-pointer rounded-md bg-[#171717] px-3 font-ds-sans text-[12px] font-medium text-white"
                    >
                      Search index
                    </button>
                  </div>
                  {entries.length > 0 && (
                    <div className="max-h-36 overflow-y-auto rounded-lg border border-[#17171714] bg-white divide-y divide-[#17171714]">
                      {entries.slice(0, 6).map((entry) => (
                        <div key={entry.file_path} className="flex items-center justify-between gap-2 px-3 py-2">
                          <div className="min-w-0">
                            <div className="truncate font-ds-mono text-[11.5px] text-[#171717]">
                              {entry.file_path}
                            </div>
                            <div className="truncate font-ds-ui text-[11px] text-[#737373]">{entry.summary}</div>
                          </div>
                          <span className="shrink-0 rounded bg-[#F5F5F5] px-1.5 py-0.5 font-ds-mono text-[10.5px] text-[#737373]">
                            {entry.kind}
                            {typeof entry.score === "number" && entry.score > 0 ? ` · ${entry.score.toFixed(2)}` : ""}
                          </span>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </div>
            )}
          </div>

          {error && <p className="font-ds-ui text-[12.5px] text-[#DA314A]">{error}</p>}
        </div>

        <div className="flex items-center justify-between gap-3 border-t border-[#17171714] bg-[#FAFAFA] px-6 py-4">
          <span className="font-ds-ui text-[12px] text-[#737373]">
            {AUTO_PR_VISIBLE
              ? "Auto PR and MCP agents check this brief on every run and never auto-merge."
              : "Shared via MCP today, and powers Auto PR guardrails when Auto PR turns on."}
          </span>
          <div className="flex gap-2">
            <button
              type="button"
              onClick={onClose}
              className="h-9 cursor-pointer rounded-md border border-[#1717171F] bg-white px-3 font-ds-sans text-[13px] font-medium text-[#171717]"
            >
              Cancel
            </button>
            <button
              type="button"
              disabled={saving}
              onClick={() => void saveBrief()}
              className="h-9 cursor-pointer rounded-md bg-[#171717] px-3.5 font-ds-sans text-[13px] font-medium text-white disabled:opacity-40"
            >
              {saving ? "Saving…" : "Confirm & Save Brief"}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

function AddRepositoryModal({
  projectId,
  installationId,
  accountLogin,
  gitlabConnected = false,
  gitlabUsername = "",
  data,
  onClose,
  onAdded,
}: {
  projectId: string;
  installationId: number;
  accountLogin: string;
  gitlabConnected?: boolean;
  gitlabUsername?: string;
  data: ReposResponse;
  onClose: () => void;
  onAdded: () => Promise<void>;
}) {
  const [provider, setProvider] = useState<"github" | "gitlab">(
    installationId ? "github" : gitlabConnected ? "gitlab" : "github"
  );
  const [options, setOptions] = useState<GitHubRepoOption[]>([]);
  const [loadingOptions, setLoadingOptions] = useState(true);
  const [query, setQuery] = useState("");
  const [picked, setPicked] = useState<GitHubRepoOption | null>(null);
  const [checked, setChecked] = useState<Record<string, boolean>>({});
  const [paths, setPaths] = useState<Record<string, string>>({});
  const [fallback, setFallback] = useState(data.repos.length === 0);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    setLoadingOptions(true);
    setError("");
    const endpoint =
      provider === "gitlab"
        ? `/api/projects/${projectId}/integrations/gitlab/repos`
        : `/api/projects/${projectId}/integrations/github_app/repos?installation_id=${installationId}`;

    api<{ repos: GitHubRepoOption[] }>(endpoint)
      .then((res) => !cancelled && setOptions(res.repos || []))
      .catch((err) => !cancelled && setError(err instanceof Error ? err.message : "Could not list repos"))
      .finally(() => !cancelled && setLoadingOptions(false));
    return () => {
      cancelled = true;
    };
  }, [projectId, installationId, provider]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") onClose();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const connected = useMemo(() => new Set(data.repos.map((r) => r.full_name.toLowerCase())), [data.repos]);
  const filtered = options.filter((o) => o.full_name.toLowerCase().includes(query.trim().toLowerCase()));
  const currentFallback = data.repos.find((r) => r.is_fallback);
  const conflicts = REPO_PLATFORMS.filter((p) => checked[p]).map((p) => ({
    platform: p,
    owner: platformOwner(data.repos, p),
  })).filter((c) => c.owner);

  async function submit() {
    if (!picked) return;
    setSaving(true);
    setError("");
    try {
      await api(`/api/projects/${projectId}/repos`, {
        method: "POST",
        body: JSON.stringify({
          provider,
          installation_id: provider === "github" ? installationId : 0,
          account_login: provider === "github" ? accountLogin : gitlabUsername,
          full_name: picked.full_name,
          default_branch: picked.default_branch,
          is_fallback: fallback,
          routes: REPO_PLATFORMS.filter((p) => checked[p]).map((p) => ({ platform: p, path: paths[p] || "" })),
        }),
      });
      await onAdded();
    } catch (err) {
      if (err instanceof ApiRequestError && err.code === "REPO_LIMIT") {
        setError("This project already has as many repos as your plan includes.");
      } else {
        setError(err instanceof Error ? err.message : "Could not add repository");
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0A0A0A66] p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="add-repo-title"
        className="flex max-h-[90vh] w-full max-w-[560px] flex-col overflow-hidden rounded-2xl bg-white shadow-[0_24px_64px_#17171740]"
      >
        <div className="flex items-start justify-between gap-4 border-b border-[#17171714] px-6 py-5">
          <div>
            <h3 id="add-repo-title" className="font-ds-sans text-[17px] font-semibold text-[#171717]">
              Add a repository
            </h3>
            <p className="mt-1 font-ds-ui text-[13px] text-[#737373]">
              Pick a repo from your connected GitHub or GitLab account, then choose the platforms it serves.{" "}
              {repoCounter(data.usage.used, data.usage.limit).replace(" repos", " repos used")}.
            </p>
          </div>
          <button type="button" aria-label="Close" onClick={onClose} className="cursor-pointer text-[#737373]">
            ✕
          </button>
        </div>

        <div className="flex flex-col gap-5 overflow-y-auto px-6 py-5">
          {installationId > 0 && gitlabConnected && (
            <div className="flex gap-2">
              <button
                type="button"
                onClick={() => {
                  setProvider("github");
                  setPicked(null);
                }}
                className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium cursor-pointer ${
                  provider === "github"
                    ? "bg-[#171717] text-white"
                    : "bg-[#F5F5F5] text-[#737373] hover:text-[#171717]"
                }`}
              >
                <GitHubMark /> GitHub
              </button>
              <button
                type="button"
                onClick={() => {
                  setProvider("gitlab");
                  setPicked(null);
                }}
                className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium cursor-pointer ${
                  provider === "gitlab"
                    ? "bg-[#FC6D26] text-white"
                    : "bg-[#F5F5F5] text-[#737373] hover:text-[#171717]"
                }`}
              >
                <GitLabMark /> GitLab
              </button>
            </div>
          )}
          <div className="flex flex-col gap-2">
            <span className="font-ds-ui text-[12px] font-medium text-[#171717]">Repository</span>
            <div className="overflow-hidden rounded-lg border border-[#1717171F]">
              <input
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Search repositories"
                className="w-full border-b border-[#17171714] px-3 py-2 font-ds-ui text-[13px] outline-none"
              />
              <div className="max-h-48 overflow-y-auto">
                <div className="bg-[#FAFAFA] px-3 py-1.5 font-ds-ui text-[11px] text-[#A3A3A3]">
                  {provider === "gitlab"
                    ? `${gitlabUsername || "GitLab"} · projects`
                    : `${accountLogin || "GitHub App"} · installation`}
                </div>
                {loadingOptions ? (
                  <p className="px-3 py-2 font-ds-ui text-[12.5px] text-[#737373]">Loading…</p>
                ) : filtered.length === 0 ? (
                  <p className="px-3 py-2 font-ds-ui text-[12.5px] text-[#737373]">No repositories match.</p>
                ) : (
                  filtered.map((o) => {
                    const isConnected = connected.has(o.full_name.toLowerCase());
                    return (
                      <label
                        key={o.full_name}
                        className={`flex items-center gap-2.5 px-3 py-2 ${
                          isConnected ? "cursor-not-allowed opacity-50" : "cursor-pointer hover:bg-[#FAFAFA]"
                        }`}
                      >
                        <input
                          type="radio"
                          name="repo"
                          disabled={isConnected}
                          checked={picked?.full_name === o.full_name}
                          onChange={() => setPicked(o)}
                        />
                        <span className="flex-1 font-ds-mono text-[12.5px] text-[#171717]">{o.full_name}</span>
                        {isConnected && (
                          <span className="font-ds-ui text-[11px] text-[#A3A3A3]">Already connected</span>
                        )}
                      </label>
                    );
                  })
                )}
              </div>
            </div>
          </div>

          <div className="flex flex-col gap-2">
            <div>
              <div className="font-ds-ui text-[12px] font-medium text-[#171717]">Platforms this repo serves</div>
              <div className="font-ds-ui text-[12px] text-[#737373]">
                Each platform routes to one repo. For a monorepo, add the folder path.
              </div>
            </div>
            <div className="flex flex-col divide-y divide-[#17171714] rounded-lg border border-[#1717171F]">
              {REPO_PLATFORMS.map((p) => {
                const owner = checked[p] ? platformOwner(data.repos, p) : undefined;
                return (
                  <div key={p} className={`flex flex-col gap-1 px-3 py-2 ${owner ? "bg-[#FEF2F2]" : ""}`}>
                    <div className="flex items-center gap-2.5">
                      <input
                        type="checkbox"
                        aria-label={repoPlatformLabel(p)}
                        checked={!!checked[p]}
                        onChange={(e) => setChecked((prev) => ({ ...prev, [p]: e.target.checked }))}
                      />
                      <PlatformIcon platform={p} />
                      <span className="w-20 font-ds-ui text-[13px] text-[#171717]">{repoPlatformLabel(p)}</span>
                      <input
                        value={paths[p] || ""}
                        onChange={(e) => setPaths((prev) => ({ ...prev, [p]: e.target.value }))}
                        placeholder={`Path (optional), e.g. apps/${p}`}
                        className="min-w-0 flex-1 rounded-md border border-[#1717171F] px-2 py-1 font-ds-mono text-[12px] outline-none"
                      />
                    </div>
                    {owner && (
                      <p className="pl-6 font-ds-ui text-[11.5px] text-[#DA314A]">
                        {repoPlatformLabel(p)} already routes to {owner.full_name}. Remove it there first, or
                        uncheck it here.
                      </p>
                    )}
                  </div>
                );
              })}
            </div>
          </div>

          <label className="flex cursor-pointer items-start gap-2.5">
            <input type="checkbox" checked={fallback} onChange={(e) => setFallback(e.target.checked)} />
            <span>
              <span className="block font-ds-ui text-[13px] font-medium text-[#171717]">Use as fallback</span>
              <span className="block font-ds-ui text-[12px] text-[#737373]">
                Reports from platforms with no repo land here.
                {currentFallback ? ` Replaces ${currentFallback.full_name}.` : ""}
              </span>
            </span>
          </label>

          {error && <p className="font-ds-ui text-[12.5px] text-[#DA314A]">{error}</p>}
        </div>

        <div className="flex items-center justify-between gap-3 border-t border-[#17171714] bg-[#FAFAFA] px-6 py-4">
          <span className="font-ds-ui text-[12px] text-[#737373]">A monorepo counts as one repo toward your plan.</span>
          <div className="flex gap-2">
            <button
              type="button"
              onClick={onClose}
              className="h-9 cursor-pointer rounded-md border border-[#1717171F] bg-white px-3 font-ds-sans text-[13px] font-medium text-[#171717]"
            >
              Cancel
            </button>
            <button
              type="button"
              disabled={!picked || saving || conflicts.length > 0}
              onClick={() => void submit()}
              className="h-9 cursor-pointer rounded-md bg-[#171717] px-3 font-ds-sans text-[13px] font-medium text-white disabled:cursor-not-allowed disabled:opacity-40"
            >
              {saving ? "Adding…" : "Add repository"}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

function KeepReposModal({
  projectId,
  projectName,
  data,
  onClose,
  onSaved,
}: {
  projectId: string;
  projectName: string;
  data: ReposResponse;
  onClose: () => void;
  onSaved: (next: ReposResponse) => void;
}) {
  const limit = data.usage.limit;
  const [keep, setKeep] = useState<Set<string>>(
    () => new Set(data.repos.filter((r) => r.is_fallback || !r.routing_paused).slice(0, limit).map((r) => r.id)),
  );
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const planName = data.plan.charAt(0).toUpperCase() + data.plan.slice(1);

  function toggle(repo: ProjectRepo) {
    if (repo.is_fallback) return;
    setKeep((prev) => {
      const next = new Set(prev);
      if (next.has(repo.id)) next.delete(repo.id);
      else if (next.size < limit) next.add(repo.id);
      return next;
    });
  }

  async function save() {
    setSaving(true);
    setError("");
    try {
      onSaved(
        await api<ReposResponse>(`/api/projects/${projectId}/repos/active`, {
          method: "POST",
          body: JSON.stringify({ keep: Array.from(keep) }),
        }),
      );
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0A0A0A66] p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="keep-repos-title"
        className="flex w-full max-w-[520px] flex-col overflow-hidden rounded-2xl bg-white shadow-[0_24px_64px_#17171740]"
      >
        <div className="border-b border-[#17171714] px-6 py-5">
          <h3 id="keep-repos-title" className="font-ds-sans text-[17px] font-semibold text-[#171717]">
            Choose {limit} repos to keep routing
          </h3>
          <p className="mt-1 font-ds-ui text-[13px] text-[#737373]">
            {projectName} moved to {planName}, which includes {limit} repos per project. This project has{" "}
            {data.repos.length}.
          </p>
        </div>
        <div className="flex flex-col divide-y divide-[#17171714] px-6">
          {data.repos.map((repo) => {
            const on = keep.has(repo.id);
            return (
              <label key={repo.id} className="flex cursor-pointer items-center gap-3 py-3">
                <input
                  type="checkbox"
                  checked={on}
                  disabled={repo.is_fallback || (!on && keep.size >= limit)}
                  onChange={() => toggle(repo)}
                />
                <span className="flex-1 font-ds-mono text-[12.5px] text-[#171717]">{repo.full_name}</span>
                <span className={`font-ds-ui text-[11.5px] ${on ? "text-[#16A34A]" : "text-[#A3A3A3]"}`}>
                  {repo.is_fallback ? "Fallback stays on" : on ? "Keeps routing" : "Paused"}
                </span>
              </label>
            );
          })}
        </div>
        <p className="mx-6 mb-4 rounded-lg bg-[#FAFAFA] p-3 font-ds-ui text-[12px] text-[#737373]">
          Paused repos stay connected but stop receiving reports. New tickets for their platforms go to the
          fallback. Nothing is deleted, and upgrading turns routing back on.
        </p>
        {error && <p className="mx-6 mb-3 font-ds-ui text-[12.5px] text-[#DA314A]">{error}</p>}
        <div className="flex items-center justify-between gap-3 border-t border-[#17171714] bg-[#FAFAFA] px-6 py-4">
          <span className="font-ds-mono text-[12px] text-[#737373]">
            {keep.size} of {limit} selected
          </span>
          <div className="flex gap-2">
            <Link
              href="/app/settings/billing"
              onClick={onClose}
              className="inline-flex h-9 items-center rounded-md border border-[#1717171F] bg-white px-3 font-ds-sans text-[13px] font-medium text-[#171717] no-underline"
            >
              Change plan
            </Link>
            <button
              type="button"
              disabled={saving}
              onClick={() => void save()}
              className="h-9 cursor-pointer rounded-md bg-[#171717] px-3 font-ds-sans text-[13px] font-medium text-white disabled:opacity-40"
            >
              {saving ? "Saving…" : `Keep these ${keep.size}`}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

function GitHubMark() {
  return (
    <svg viewBox="0 0 16 16" className="h-4 w-4 shrink-0" aria-hidden fill="#171717">
      <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0016 8c0-4.42-3.58-8-8-8z" />
    </svg>
  );
}

function GitLabMark() {
  return (
    <svg viewBox="0 0 16 16" className="h-4 w-4 shrink-0" aria-hidden fill="#FC6D26">
      <path d="M15.97 9.058l-.8-2.464a.54.54 0 00-.206-.276.545.545 0 00-.342-.08.542.542 0 00-.327.126.548.548 0 00-.174.298L12.9 10.42H3.102L1.878 6.662a.544.544 0 00-.174-.298.546.546 0 00-.328-.126.547.547 0 00-.342.08.543.543 0 00-.206.276l-.8 2.464a.81.81 0 00.294.898l7.444 5.408a.542.542 0 00.64 0l7.444-5.408a.81.81 0 00.294-.898z" />
    </svg>
  );
}

export function PlatformIcon({ platform }: { platform: RepoPlatform | string }) {
  const glyph: Record<string, string> = { web: "◍", android: "▯", ios: "◉", backend: "▤", shared: "◇" };
  return (
    <span aria-hidden className="font-ds-ui text-[11px] text-[#737373]">
      {glyph[platform] || "•"}
    </span>
  );
}

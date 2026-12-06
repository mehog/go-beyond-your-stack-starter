import { Dashboard, PendingProposal, PathStep } from '../models/api';

export interface ProposalLineItem {
  type: string;
  summary: string;
  rationale: string;
}

export interface ProposalViewModel {
  title: string;
  bridgeNotes: string;
  before: string[];
  after: string[];
  showPathPreview: boolean;
  movedSkill?: string;
  items: ProposalLineItem[];
}

type RawProposal = {
  type?: string;
  graph_id?: number;
  graphId?: number;
  after_graph_id?: number;
  afterGraphId?: number;
  rationale?: string;
};

type RawPending = {
  bridge_notes?: string;
  bridgeNotes?: string;
  proposals?: RawProposal[] | null;
  title?: string;
  before?: string[];
  after?: string[];
  pathKeys?: string[];
};

function pathNames(path: PathStep[]): string[] {
  return path.map((s) => s.name);
}

function nameForGraph(path: PathStep[], graphId: number): string {
  const hit = path.find((s) => s.graphSkillId === graphId);
  return hit?.name ?? `skill #${graphId}`;
}

function coerceProposals(raw: RawPending | null | undefined): RawProposal[] {
  if (!raw?.proposals || !Array.isArray(raw.proposals)) {
    return [];
  }
  return raw.proposals;
}

function graphId(p: RawProposal): number {
  return p.graph_id ?? p.graphId ?? 0;
}

function afterGraphId(p: RawProposal): number {
  return p.after_graph_id ?? p.afterGraphId ?? 0;
}

function bridgeNotes(raw: RawPending): string {
  return (raw.bridge_notes ?? raw.bridgeNotes ?? '').trim();
}

function reorderTitle(path: PathStep[], p: RawProposal): string {
  const move = graphId(p);
  const after = afterGraphId(p);
  if (move === 0) {
    return 'Reorder learning path';
  }
  const moveName = nameForGraph(path, move);
  if (after === 0) {
    return `Move ${moveName} to the front`;
  }
  const afterName = nameForGraph(path, after);
  return `Move ${moveName} to after ${afterName}`;
}

function pathOrderChanged(before: string[], after: string[]): boolean {
  if (before.length !== after.length) {
    return true;
  }
  return before.some((name, i) => name !== after[i]);
}

function detectMovedSkill(before: string[], after: string[]): string | undefined {
  if (before.length !== after.length) {
    return undefined;
  }
  const diffs = before.filter((name, i) => name !== after[i]);
  if (diffs.length === 0) {
    return undefined;
  }
  return diffs[0];
}

/** Normalize dashboard fields after API fetch. */
export function normalizeDashboard(d: Dashboard): Dashboard {
  const profileSkills = d.profileSkills ?? [];
  let pending = d.pendingProposal;
  if (pending) {
    pending = normalizePendingShape(pending);
  }
  return { ...d, profileSkills, pendingProposal: pending };
}

function normalizePendingShape(p: PendingProposal): PendingProposal {
  const raw = p as PendingProposal & RawPending;
  const proposals = coerceProposals(raw).map((item) => ({
    type: item.type ?? '',
    graph_id: graphId(item),
    after_graph_id: afterGraphId(item),
    rationale: item.rationale ?? '',
  }));
  return {
    bridge_notes: bridgeNotes(raw),
    proposals,
    title: raw.title,
    before: raw.before,
    after: raw.after,
    pathKeys: raw.pathKeys,
  };
}

export function buildProposalView(d: Dashboard): ProposalViewModel | null {
  if (!d.pendingProposal || !d.proposalId) {
    return null;
  }
  const raw = d.pendingProposal as PendingProposal & RawPending;
  const proposals = coerceProposals(raw);
  if (proposals.length === 0) {
    return null;
  }

  const before =
    raw.before && raw.before.length > 0 ? [...raw.before] : pathNames(d.path ?? []);
  const after = raw.after && raw.after.length > 0 ? [...raw.after] : [...before];
  const title =
    raw.title?.trim() ||
    (proposals[0]?.type === 'reorder'
      ? reorderTitle(d.path ?? [], proposals[0])
      : proposals[0]?.type === 'waive'
        ? `Skip ${nameForGraph(d.path ?? [], graphId(proposals[0]))}`
        : 'Proposed change');

  const items: ProposalLineItem[] = proposals.map((p) => {
    const type = p.type ?? 'change';
    let summary = '';
    if (type === 'reorder') {
      summary = reorderTitle(d.path ?? [], p);
    } else if (type === 'waive') {
      summary = `Skip ${nameForGraph(d.path ?? [], graphId(p))}`;
    } else {
      summary = type;
    }
    return { type, summary, rationale: (p.rationale ?? '').trim() };
  });

  const showPathPreview = after.length > 0 && pathOrderChanged(before, after);

  return {
    title,
    bridgeNotes: bridgeNotes(raw),
    before,
    after,
    showPathPreview,
    movedSkill: showPathPreview ? detectMovedSkill(before, after) : undefined,
    items,
  };
}
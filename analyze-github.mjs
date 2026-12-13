#!/usr/bin/env node

import { existsSync, readFileSync } from 'fs';
import { join, dirname } from 'path';
import { fileURLToPath } from 'url';

const GH_API = 'https://api.github.com';

function help() {
  console.log(`analyze-github.mjs — Fetch GitHub profile/repo/org data

Usage:
  node analyze-github.mjs <input>       → JSON to stdout
  node analyze-github.mjs --help         → this message

Input formats:
  username         → profile/org analysis (ri5hii)
  owner/repo       → repo analysis (ri5hii/Machina)
  full URL         → auto-parsed (https://github.com/ri5hii)
`);
  process.exit(0);
}

function parseInput(raw) {
  raw = raw.trim();

  if (raw === '--help') help();

  // Full URL
  const urlMatch = raw.match(/github\.com\/([^/]+)(?:\/([^/\s?#]+))?/);
  if (urlMatch) {
    const [, owner, repo] = urlMatch;
    if (repo) return { type: 'repo', owner, repo };
    return { type: 'user', username: owner };
  }

  // owner/repo
  const slashMatch = raw.match(/^([\w.-]+)\/([\w.-]+)$/);
  if (slashMatch) {
    return { type: 'repo', owner: slashMatch[1], repo: slashMatch[2] };
  }

  // Plain username or org
  return { type: 'user', username: raw };
}

class GitHubFetcher {
  constructor() {
    this.used = 0;
    this.limit = 60;
    this.remaining = 60;
    this.token = process.env.GITHUB_TOKEN || '';
  }

  updateRateLimit(headers) {
    if (headers.has('x-ratelimit-remaining')) {
      this.remaining = parseInt(headers.get('x-ratelimit-remaining'));
      this.limit = parseInt(headers.get('x-ratelimit-limit'));
    }
    this.used = this.limit - this.remaining;
  }

  async fetch(url) {
    const headers = { Accept: 'application/vnd.github.v3+json', 'User-Agent': 'career-ops-analyze-github' };
    if (this.token) headers.Authorization = `Bearer ${this.token}`;
    const resp = await globalThis.fetch(url, { headers });
    this.updateRateLimit(resp.headers);

    if (resp.status === 403 && this.remaining === 0) {
      return { error: 'rate_limited', message: `GitHub API rate limit reached (${this.limit}/${this.limit} used). Try again later or set GITHUB_TOKEN.` };
    }
    if (resp.status === 404) {
      return { error: 'not_found', message: `Not found on GitHub: ${url}` };
    }
    if (!resp.ok) {
      return { error: 'http_error', message: `HTTP ${resp.status} from ${url}` };
    }

    // Check content-type for non-JSON responses (e.g., README)
    const ct = resp.headers.get('content-type') || '';
    if (ct.includes('application/json')) {
      return await resp.json();
    }
    return await resp.text();
  }

  async fetchPaginated(url, maxPages = 2) {
    const results = [];
    let page = 1;
    while (page <= maxPages) {
      const sep = url.includes('?') ? '&' : '?';
      const data = await this.fetch(`${url}${sep}per_page=100&page=${page}`);
      if (data?.error) return data;
      if (!Array.isArray(data)) break;
      results.push(...data);
      if (data.length < 100) break;
      page++;
    }
    return results;
  }
}

function summarizeLanguages(repoLanguages) {
  const total = {};
  for (const langs of Object.values(repoLanguages)) {
    if (!langs || typeof langs !== 'object') continue;
    for (const [lang, bytes] of Object.entries(langs)) {
      total[lang] = (total[lang] || 0) + bytes;
    }
  }
  const totalBytes = Object.values(total).reduce((a, b) => a + b, 0);
  if (totalBytes === 0) return {};
  const sorted = Object.entries(total).sort((a, b) => b[1] - a[1]);
  const breakdown = {};
  for (const [lang, bytes] of sorted) {
    breakdown[lang] = { bytes, pct: Math.round((bytes / totalBytes) * 100) };
  }
  return breakdown;
}

function summarizeRepos(repos) {
  if (!Array.isArray(repos)) return { count: 0, totalStars: 0, totalForks: 0, topRepos: [] };
  const nonForks = repos.filter(r => !r.fork && r.language);
  const languageCounts = {};
  for (const r of nonForks) {
    if (r.language) languageCounts[r.language] = (languageCounts[r.language] || 0) + 1;
  }
  const topLanguages = Object.entries(languageCounts)
    .sort((a, b) => b[1] - a[1])
    .slice(0, 10)
    .map(([lang, count]) => ({ language: lang, repoCount: count }));

  const sorted = [...repos].sort((a, b) => b.stargazers_count - a.stargazers_count);
  const topRepos = sorted.slice(0, 10).map(r => ({
    name: r.name,
    language: r.language,
    stars: r.stargazers_count,
    forks: r.forks_count,
    description: r.description || '',
    pushedAt: r.pushed_at,
    hasReadme: r.has_readme ?? !!r.size,
    hasLicense: !!r.license,
    hasTopics: Array.isArray(r.topics) && r.topics.length > 0,
  }));

  return {
    count: repos.length,
    countNonFork: repos.filter(r => !r.fork).length,
    totalStars: repos.reduce((a, r) => a + r.stargazers_count, 0),
    totalForks: repos.reduce((a, r) => a + r.forks_count, 0),
    topRepos,
    topLanguages,
    withDescription: repos.filter(r => r.description).length,
    withLicense: repos.filter(r => r.license).length,
    withTopics: repos.filter(r => Array.isArray(r.topics) && r.topics.length > 0).length,
  };
}

function summarizeEvents(events) {
  if (!Array.isArray(events)) return [];
  return events.slice(0, 10).map(e => ({
    type: e.type,
    repo: e.repo?.name || '',
    createdAt: e.created_at,
  }));
}

async function analyzeUser(fetcher, username) {
  const profile = await fetcher.fetch(`${GH_API}/users/${username}`);
  if (profile?.error) return profile;

  const repos = await fetcher.fetchPaginated(`${GH_API}/users/${username}/repos?sort=updated`, 3);
  const events = await fetcher.fetch(`${GH_API}/users/${username}/events?per_page=10`);

  // Fetch languages for all repos
  const repoLanguages = {};
  if (Array.isArray(repos) && repos.length > 0) {
    const langPromises = repos
      .filter(r => !r.fork)
      .slice(0, 30)
      .map(async (r) => {
        try {
          const langs = await fetcher.fetch(r.languages_url);
          if (langs && !langs.error) repoLanguages[r.full_name] = langs;
        } catch (_) {
          // skip failed language fetches
        }
      });
    await Promise.allSettled(langPromises);
  }

  const languageBreakdown = summarizeLanguages(repoLanguages);
  const repoSynthesis = summarizeRepos(repos);
  const eventSummary = summarizeEvents(events);

  // Check if it's actually an org
  const isOrg = profile.type === 'Organization';

  return {
    type: 'user',
    input: username,
    fetchedAt: new Date().toISOString(),
    rateLimit: { used: fetcher.used, remaining: fetcher.remaining, limit: fetcher.limit },
    data: {
      profile: {
        login: profile.login,
        name: profile.name,
        bio: profile.bio,
        location: profile.location,
        company: profile.company,
        blog: profile.blog,
        email: profile.email,
        twitter: profile.twitter_username,
        followers: profile.followers,
        following: profile.following,
        publicRepos: profile.public_repos,
        publicGists: profile.public_gists,
        createdAt: profile.created_at,
        updatedAt: profile.updated_at,
        htmlUrl: profile.html_url,
        type: profile.type,
        hireable: profile.hireable,
      },
      repos: repos || [],
      repoLanguages,
      languageBreakdown,
      repoSynthesis,
      events: eventSummary,
    },
    summary: {
      label: profile.name || profile.login,
      type: isOrg ? 'Organization' : 'User',
      isOrg,
      profileCompleteness: {
        hasBio: !!profile.bio,
        hasLocation: !!profile.location,
        hasCompany: !!profile.company,
        hasBlog: !!profile.blog,
        hasEmail: !!profile.email,
        hasTwitter: !!profile.twitter_username,
        score: [profile.bio, profile.location, profile.company, profile.blog, profile.email, profile.twitter_username]
          .filter(Boolean).length,
        maxScore: 6,
      },
      repoStats: repoSynthesis,
      languageBreakdown,
      events: eventSummary,
    },
  };
}

async function analyzeRepo(fetcher, owner, repo) {
  const repoData = await fetcher.fetch(`${GH_API}/repos/${owner}/${repo}`);
  if (repoData?.error) return repoData;

  const languages = await fetcher.fetch(`${GH_API}/repos/${owner}/${repo}/languages`);
  const readmeRaw = await fetcher.fetch(`${GH_API}/repos/${owner}/${repo}/readme`);
  let readmeText = null;
  if (readmeRaw && !readmeRaw.error && typeof readmeRaw === 'object' && readmeRaw.content) {
    readmeText = Buffer.from(readmeRaw.content, 'base64').toString('utf-8').slice(0, 3000);
  }

  return {
    type: 'repo',
    input: `${owner}/${repo}`,
    fetchedAt: new Date().toISOString(),
    rateLimit: { used: fetcher.used, remaining: fetcher.remaining, limit: fetcher.limit },
    data: {
      repo: {
        name: repoData.name,
        fullName: repoData.full_name,
        description: repoData.description,
        language: repoData.language,
        topics: repoData.topics || [],
        stargazersCount: repoData.stargazers_count,
        forksCount: repoData.forks_count,
        watchersCount: repoData.watchers_count,
        openIssuesCount: repoData.open_issues_count,
        license: repoData.license?.spdx_id || null,
        size: repoData.size,
        pushedAt: repoData.pushed_at,
        createdAt: repoData.created_at,
        updatedAt: repoData.updated_at,
        htmlUrl: repoData.html_url,
        hasWiki: repoData.has_wiki,
        hasPages: repoData.has_pages,
        hasProjects: repoData.has_projects,
        archived: repoData.archived,
        disabled: repoData.disabled,
        fork: repoData.fork,
        parent: repoData.parent ? { fullName: repoData.parent.full_name, htmlUrl: repoData.parent.html_url } : null,
      },
      languages,
      languageBreakdown: (() => {
        if (!languages || typeof languages !== 'object') return {};
        const total = Object.values(languages).reduce((a, b) => a + b, 0);
        if (total === 0) return {};
        const sorted = Object.entries(languages).sort((a, b) => b[1] - a[1]);
        const breakdown = {};
        for (const [lang, bytes] of sorted) {
          breakdown[lang] = { bytes, pct: Math.round((bytes / total) * 100) };
        }
        return breakdown;
      })(),
      readme: readmeText,
    },
    summary: {
      fullName: repoData.full_name,
      description: repoData.description,
      language: repoData.language,
      topics: repoData.topics || [],
      stars: repoData.stargazers_count,
      forks: repoData.forks_count,
      openIssues: repoData.open_issues_count,
      license: repoData.license?.spdx_id || null,
      lastPush: repoData.pushed_at,
      archived: repoData.archived,
      fork: repoData.fork,
      hasReadme: !!readmeText,
      hasWiki: repoData.has_wiki,
      health: {
        staleDays: repoData.pushed_at
          ? Math.floor((Date.now() - new Date(repoData.pushed_at).getTime()) / (1000 * 60 * 60 * 24))
          : null,
        starRating: repoData.stargazers_count > 100 ? 'popular' : repoData.stargazers_count > 10 ? 'notable' : 'emerging',
        maintenanceMode: repoData.archived || (repoData.pushed_at && (Date.now() - new Date(repoData.pushed_at).getTime()) > 365 * 24 * 60 * 60 * 1000),
      },
    },
  };
}

async function main() {
  const args = process.argv.slice(2);
  if (args.length === 0 || args[0] === '--help') help();

  const input = args[0];
  const parsed = parseInput(input);
  const fetcher = new GitHubFetcher();

  let result;
  if (parsed.type === 'repo') {
    result = await analyzeRepo(fetcher, parsed.owner, parsed.repo);
  } else {
    result = await analyzeUser(fetcher, parsed.username);
  }

  if (result?.error) {
    console.log(JSON.stringify({ error: true, errorType: result.error, message: result.message }, null, 2));
    process.exit(result.error === 'rate_limited' ? 2 : result.error === 'not_found' ? 3 : 1);
  }

  console.log(JSON.stringify(result, null, 2));
}

main().catch(err => {
  console.log(JSON.stringify({ error: true, errorType: 'unhandled', message: err.message, stack: err.stack }, null, 2));
  process.exit(1);
});

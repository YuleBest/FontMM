#!/usr/bin/env node
// dev/sync-gitea-release.mjs — 将 GitHub Release 按约定格式同步到 Gitea
//
// 工作流需提供:
//   GITHUB_TOKEN       读取当前 Release 正文与资产 SHA256 (由 GitHub Actions 注入)
//   GITEA_TOKEN        创建/更新 Gitea Release、触发镜像同步
//   GITHUB_REPOSITORY  如 YuleBest/FontMM
//   RELEASE_TAG        本次发布的 tag
//
// 可选环境变量: GITEA_URL, GITEA_REPO, GITEA_TARGET, GITEA_ACCELERATOR_URL。
// 脚本幂等: Gitea Release 已存在时更新，不重复创建；不会向 Gitea 上传附件。
import { log, die } from './lib/log.mjs';

const required = (name) => {
  const value = process.env[name]?.trim();
  if (!value) die(`缺少环境变量 ${name}`);
  return value;
};

const githubRepo = required('GITHUB_REPOSITORY');
const tag = required('RELEASE_TAG');
const githubToken = required('GITHUB_TOKEN');
const giteaToken = required('GITEA_TOKEN');
const giteaUrl = (process.env.GITEA_URL?.trim() || 'https://git.yule.best').replace(/\/+$/, '');
const giteaRepo = process.env.GITEA_REPO?.trim() || githubRepo;
const giteaTarget = process.env.GITEA_TARGET?.trim() || 'main';
const acceleratorUrl = (process.env.GITEA_ACCELERATOR_URL?.trim() || 'https://gh.yule.best').replace(
  /\/+$/,
  '',
);
const timeoutSeconds = Number(process.env.GITEA_SYNC_TIMEOUT_SECONDS || 180);
if (!Number.isFinite(timeoutSeconds) || timeoutSeconds <= 0) {
  die('GITEA_SYNC_TIMEOUT_SECONDS 必须为正数');
}
const timeoutMs = timeoutSeconds * 1000;
const githubApi = (process.env.GITHUB_API_URL?.trim() || 'https://api.github.com').replace(/\/+$/, '');
const giteaApi = `${giteaUrl}/api/v1/repos/${giteaRepo}`;

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function request(url, { method = 'GET', token, gitea = false, body, allow404 = false } = {}) {
  const headers = {
    Accept: gitea ? 'application/json' : 'application/vnd.github+json',
    'User-Agent': 'FontMM-Release-Sync',
  };
  if (token) headers.Authorization = gitea ? `token ${token}` : `Bearer ${token}`;
  if (body !== undefined) headers['Content-Type'] = 'application/json';

  for (let attempt = 1; attempt <= 3; attempt++) {
    let response;
    try {
      response = await fetch(url, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch (error) {
      if (attempt === 3) throw error;
      await sleep(attempt * 1000);
      continue;
    }
    if (response.status >= 500 && attempt < 3) {
      await sleep(attempt * 1000);
      continue;
    }
    const text = await response.text();
    let data = null;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = text;
      }
    }
    if (allow404 && response.status === 404) return { status: response.status, data };
    if (!response.ok) {
      throw new Error(`${method} ${url} -> HTTP ${response.status}${text ? `: ${text.slice(0, 500)}` : ''}`);
    }
    return { status: response.status, data };
  }
}

function buildReleaseBody(githubBody, assets) {
  const notes = (githubBody || '').trim();
  const preplace = assets[0];
  const template = assets[1];
  const links = (urlPrefix) =>
    [
      `- [${preplace.name}](${urlPrefix ? `${urlPrefix}/${preplace.url}` : preplace.url}) | sha256:\`${preplace.sha256}\``,
      `- [${template.name}](${urlPrefix ? `${urlPrefix}/${template.url}` : template.url}) | sha256:\`${template.sha256}\``,
    ].join('\n');

  return [
    notes,
    '',
    '---',
    '',
    '## 下载',
    '',
    '### 国内加速源',
    '',
    links(acceleratorUrl),
    '',
    '### GitHub 源',
    '',
    links(''),
  ]
    .join('\n')
    .trimEnd();
}

async function loadGithubRelease() {
  const url = `${githubApi}/repos/${githubRepo}/releases/tags/${encodeURIComponent(tag)}`;
  const deadline = Date.now() + timeoutMs;
  let lastProblem = '等待 GitHub Release 资产就绪';

  while (Date.now() < deadline) {
    const { data } = await request(url, { token: githubToken });
    const wanted = [
      `FontMM_${tag}_preplace.zip`,
      `FontMM_${tag}_template.zip`,
      `FontMM_${tag}_preplace.zip.sha256`,
      `FontMM_${tag}_template.zip.sha256`,
    ];
    const assetsByName = new Map((data.assets || []).map((asset) => [asset.name, asset]));
    if (!wanted.every((name) => assetsByName.has(name))) {
      lastProblem = 'GitHub Release 四个资产尚未全部就绪';
      await sleep(3000);
      continue;
    }

    const zips = wanted.slice(0, 2).map((name) => assetsByName.get(name));
    if (zips.some((asset) => !/^sha256:[0-9a-f]{64}$/i.test(asset.digest || ''))) {
      lastProblem = 'GitHub Release 资产 SHA256 尚未生成';
      await sleep(3000);
      continue;
    }

    return {
      release: data,
      assets: zips.map((asset) => ({
        name: asset.name,
        url: asset.browser_download_url,
        sha256: asset.digest.slice('sha256:'.length).toLowerCase(),
      })),
    };
  }
  throw new Error(`${lastProblem} (${Math.round(timeoutMs / 1000)}s 超时)`);
}

async function waitForGiteaTag(expectedCommit) {
  const url = `${giteaApi}/tags/${encodeURIComponent(tag)}`;
  const deadline = Date.now() + timeoutMs;
  let lastCommit = '';

  while (Date.now() < deadline) {
    const { status, data } = await request(url, { token: giteaToken, gitea: true, allow404: true });
    if (status === 200) {
      lastCommit = data?.commit?.sha || '';
      if (lastCommit === expectedCommit) return;
      if (lastCommit) {
        throw new Error(`Gitea Tag ${tag} 指向 ${lastCommit}，与 GitHub 的 ${expectedCommit} 不一致`);
      }
    }
    await sleep(3000);
  }
  throw new Error(
    `等待 Gitea 镜像同步 Tag ${tag} 超时${lastCommit ? ` (commit=${lastCommit})` : ''}`,
  );
}

async function upsertGiteaRelease(body, prerelease) {
  const releaseByTag = `${giteaApi}/releases/tags/${encodeURIComponent(tag)}`;
  const existing = await request(releaseByTag, {
    token: giteaToken,
    gitea: true,
    allow404: true,
  });

  if (existing.status === 200) {
    const { data } = await request(`${giteaApi}/releases/${existing.data.id}`, {
      method: 'PATCH',
      token: giteaToken,
      gitea: true,
      body: {
        name: tag,
        body,
        draft: false,
        prerelease,
      },
    });
    log.ok(`已更新 Gitea Release: ${data.html_url || data.url}`);
    return data;
  }

  const { data } = await request(`${giteaApi}/releases`, {
    method: 'POST',
    token: giteaToken,
    gitea: true,
    body: {
      tag_name: tag,
      target_commitish: giteaTarget,
      name: tag,
      body,
      draft: false,
      prerelease,
    },
  });
  log.ok(`已创建 Gitea Release: ${data.html_url || data.url}`);
  return data;
}

try {
  log.step(`读取 GitHub Release ${tag}...`);
  const { release, assets } = await loadGithubRelease();

  const commitUrl = `${githubApi}/repos/${githubRepo}/commits/${encodeURIComponent(tag)}`;
  const { data: commit } = await request(commitUrl, { token: githubToken });
  const expectedCommit = commit.sha;

  log.step('触发 Gitea 镜像同步...');
  await request(`${giteaApi}/mirror-sync`, {
    method: 'POST',
    token: giteaToken,
    gitea: true,
  });
  await waitForGiteaTag(expectedCommit);
  log.ok(`Gitea Tag 已同步到 ${expectedCommit.slice(0, 12)}`);

  const body = buildReleaseBody(release.body, assets);
  const synced = await upsertGiteaRelease(body, Boolean(release.prerelease));
  log.detail(`title=${synced.name} prerelease=${synced.prerelease} draft=${synced.draft}`);
} catch (error) {
  die(error instanceof Error ? error.message : String(error));
}

// === State ===
let caExists = false;

// === Init ===
document.addEventListener('DOMContentLoaded', () => {
    checkCAStatus();
    loadCertificates();
});

// === Toast ===
function showToast(message, type) {
    const toast = document.getElementById('toast');
    toast.textContent = message;
    toast.className = 'toast ' + type + ' show';
    setTimeout(() => {
        toast.classList.remove('show');
    }, 3500);
}

// === Domain Validation ===
function validateDomain() {
    const input = document.getElementById('domain-input');
    const errorEl = document.getElementById('domain-error');
    const btn = document.getElementById('btn-issue');
    const domain = input.value.trim();

    if (!domain) {
        errorEl.textContent = '';
        input.classList.remove('error');
        btn.disabled = !caExists;
        return;
    }

    const pattern = /^(\*\.)?([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$/;
    if (!pattern.test(domain)) {
        errorEl.textContent = '域名格式无效。支持：www.example.com 或 *.example.com';
        input.classList.add('error');
        btn.disabled = true;
    } else if (domain.length > 255) {
        errorEl.textContent = '域名长度不能超过255个字符';
        input.classList.add('error');
        btn.disabled = true;
    } else {
        errorEl.textContent = '';
        input.classList.remove('error');
        btn.disabled = !caExists;
    }
}

// === CA Status ===
async function checkCAStatus() {
    try {
        const resp = await fetch('/api/ca/status');
        const data = await resp.json();
        updateCAStatus(data);
    } catch (err) {
        console.error('Failed to check CA status:', err);
        showToast('获取CA状态失败', 'error');
    }
}

function updateCAStatus(data) {
    caExists = data.exists;

    // Stats cards
    const statCaStatus = document.getElementById('stat-ca-status');
    const statCaExpiry = document.getElementById('stat-ca-expiry');

    // CA panel elements
    const caDetail = document.getElementById('ca-detail');
    const caEmpty = document.getElementById('ca-empty');
    const caBadge = document.getElementById('ca-badge');
    const btnGenerate = document.getElementById('btn-generate-ca');
    const btnDownload = document.getElementById('btn-download-ca');
    const btnIssue = document.getElementById('btn-issue');

    if (data.exists) {
        // Stats
        statCaStatus.textContent = '已生成';
        statCaStatus.style.color = '#059669';
        statCaExpiry.textContent = formatDateShort(data.expires);

        // Badge
        caBadge.textContent = '已生成';
        caBadge.className = 'badge active';

        // Detail
        caDetail.style.display = 'block';
        caEmpty.style.display = 'none';
        document.getElementById('ca-subject').textContent = data.subject || '-';
        document.getElementById('ca-issuer').textContent = data.issuer || '-';
        document.getElementById('ca-issued').textContent = data.expires
            ? formatDate(subYears(data.expires, 10)) : '-';
        document.getElementById('ca-expires').textContent = formatDate(data.expires) || '-';

        // Buttons
        btnGenerate.style.display = 'none';
        btnDownload.style.display = 'inline-flex';

        const domainInput = document.getElementById('domain-input');
        btnIssue.disabled = !domainInput.value.trim();
    } else {
        // Stats
        statCaStatus.textContent = '未生成';
        statCaStatus.style.color = '';
        statCaExpiry.textContent = '--';

        // Badge
        caBadge.textContent = '未生成';
        caBadge.className = 'badge inactive';

        // Detail
        caDetail.style.display = 'none';
        caEmpty.style.display = 'block';

        // Buttons
        btnGenerate.style.display = 'inline-flex';
        btnDownload.style.display = 'none';
        btnIssue.disabled = true;
    }

    validateDomain();
}

// === Generate CA ===
async function generateCA() {
    const btn = document.getElementById('btn-generate-ca');
    btn.disabled = true;
    btn.innerHTML = '<span class="spinner"></span> 生成中...';

    try {
        const resp = await fetch('/api/ca/generate', { method: 'POST' });
        const data = await resp.json();

        if (resp.ok) {
            showToast('CA 根证书生成成功！', 'success');
            await checkCAStatus();
        } else {
            showToast(data.error || '生成CA失败', 'error');
        }
    } catch (err) {
        console.error('Failed to generate CA:', err);
        showToast('生成CA失败: ' + err.message, 'error');
    } finally {
        btn.disabled = false;
        btn.innerHTML = '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg> 生成 CA 根证书';
    }
}

// === Download CA ===
function downloadCA() {
    window.open('/api/ca/download', '_blank');
}

// === Issue Certificate ===
async function issueCertificate() {
    const input = document.getElementById('domain-input');
    const btn = document.getElementById('btn-issue');
    const domain = input.value.trim();

    if (!domain) {
        showToast('请输入域名', 'error');
        return;
    }

    btn.disabled = true;
    btn.innerHTML = '<span class="spinner"></span> 签发中...';

    try {
        const resp = await fetch('/api/certificates', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ domain: domain })
        });
        const data = await resp.json();

        if (resp.ok) {
            showToast('证书签发成功！域名: ' + domain, 'success');
            input.value = '';
            validateDomain();
            await loadCertificates();
        } else {
            showToast(data.error || '签发失败', 'error');
        }
    } catch (err) {
        console.error('Failed to issue certificate:', err);
        showToast('签发失败: ' + err.message, 'error');
    } finally {
        btn.disabled = false;
        btn.innerHTML = '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 10 4 15 9 20"/><path d="M20 4v7a4 4 0 0 1-4 4H4"/></svg> 签发证书';
    }
}

// === Load Certificates ===
async function loadCertificates() {
    try {
        const resp = await fetch('/api/certificates');
        const data = await resp.json();
        renderCertificates(data);
        updateStats(data);
    } catch (err) {
        console.error('Failed to load certificates:', err);
    }
}

function updateStats(certs) {
    const count = certs ? certs.length : 0;
    document.getElementById('stat-cert-count').textContent = count;
    document.getElementById('cert-count-badge').textContent = count + ' 条记录';
}

function renderCertificates(certs) {
    const tbody = document.getElementById('cert-tbody');

    if (!certs || certs.length === 0) {
        tbody.innerHTML = `<tr class="empty-row">
            <td colspan="6">
                <div class="empty-inline">
                    <span class="empty-inline-icon">&#x1f4ed;</span>
                    <span>暂无已签发的证书</span>
                </div>
            </td>
        </tr>`;
        return;
    }

    tbody.innerHTML = certs.map(cert => `
        <tr>
            <td><span class="id-cell">#${cert.id}</span></td>
            <td><span class="domain-cell">${escapeHtml(cert.domain)}</span></td>
            <td><span class="serial-cell" title="${escapeHtml(cert.serial_number)}">${escapeHtml(cert.serial_number)}</span></td>
            <td><span class="date-cell">${formatDate(cert.issued_at)}</span></td>
            <td><span class="date-cell">${formatDate(cert.expires_at)}</span></td>
            <td>
                <div class="action-btns">
                    <button class="btn btn-sm btn-success" onclick="downloadCert(${cert.id})" title="下载证书 PEM">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
                            <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/>
                            <polyline points="7 10 12 15 17 10"/>
                            <line x1="12" y1="15" x2="12" y2="3"/>
                        </svg>
                        证书
                    </button>
                    <button class="btn btn-sm btn-warning" onclick="downloadKey(${cert.id})" title="下载私钥 PEM">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
                            <rect x="3" y="11" width="18" height="11" rx="2" ry="2"/>
                            <path d="M7 11V7a5 5 0 0 1 10 0v4"/>
                        </svg>
                        私钥
                    </button>
                    <button class="btn btn-sm btn-purple" onclick="downloadFullchain(${cert.id})" title="下载完整证书链">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
                            <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>
                        </svg>
                        证书链
                    </button>
                </div>
            </td>
        </tr>
    `).join('');
}

function downloadCert(id) {
    window.open('/api/certificates/' + id + '/download', '_blank');
}

function downloadKey(id) {
    window.open('/api/certificates/' + id + '/key', '_blank');
}

function downloadFullchain(id) {
    window.open('/api/certificates/' + id + '/fullchain', '_blank');
}

// === Helpers ===
function formatDate(dateStr) {
    if (!dateStr) return '-';
    const d = new Date(dateStr);
    if (isNaN(d.getTime())) return dateStr;
    return d.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
    });
}

function formatDateShort(dateStr) {
    if (!dateStr) return '--';
    const d = new Date(dateStr);
    if (isNaN(d.getTime())) return '--';
    return d.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
    });
}

function subYears(dateStr, years) {
    const d = new Date(dateStr);
    if (isNaN(d.getTime())) return dateStr;
    d.setFullYear(d.getFullYear() - years);
    return d.toISOString();
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
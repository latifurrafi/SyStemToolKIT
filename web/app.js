// SySToolkiT Web Dashboard - Main JavaScript
// Handles all UI interactions and API calls

// API Base URL - Update this to match your backend
const API_BASE = 'http://localhost:8080';

// Panel management
let currentPanel = null;
let monitorInterval = null;

// Initialize on page load
document.addEventListener('DOMContentLoaded', () => {
    // Show AI Agent panel by default
    showPanel('ai-agent');
});

/**
 * Show a specific panel and hide others
 */
function showPanel(panelId) {
    // Hide all panels
    document.querySelectorAll('.panel').forEach(panel => {
        panel.classList.add('hidden');
    });

    // Remove active state from all nav items
    document.querySelectorAll('.nav-item').forEach(item => {
        item.classList.remove('bg-slate-700');
    });

    // Show selected panel
    const panel = document.getElementById(`panel-${panelId}`);
    if (panel) {
        panel.classList.remove('hidden');
    }

    // Set active nav item
    const navItem = document.querySelector(`[data-panel="${panelId}"]`);
    if (navItem) {
        navItem.classList.add('bg-slate-700');
    }

    currentPanel = panelId;

    // Handle panel-specific initialization
    if (panelId === 'process-monitor') {
        startProcessMonitor();
    } else {
        stopProcessMonitor();
    }
}

/**
 * AI Agent Functions
 */
async function runAIAgent() {
    const urlInput = document.getElementById('ai-url-input');
    const url = urlInput.value.trim();
    const outputDiv = document.getElementById('ai-output');
    const outputContent = document.getElementById('ai-output-content');
    const errorDiv = document.getElementById('ai-error');
    const loadingSpan = document.getElementById('ai-loading');
    const buttonText = document.getElementById('ai-button-text');

    if (!url) {
        showError('ai-error', 'ai-error-message', 'Please enter a URL');
        return;
    }

    // Show loading state
    loadingSpan.classList.remove('hidden');
    buttonText.classList.add('hidden');
    outputDiv.classList.add('hidden');
    errorDiv.classList.add('hidden');

    try {
        const response = await fetch(`${API_BASE}/ai-agent?url=${encodeURIComponent(url)}`);

        const text = await response.text();
        if (!response.ok) {
            throw new Error(text || `HTTP ${response.status}: ${response.statusText}`);
        }

        outputContent.textContent = text;
        outputDiv.classList.remove('hidden');
    } catch (error) {
        showError('ai-error', 'ai-error-message', `Error: ${error.message}`);
    } finally {
        loadingSpan.classList.add('hidden');
        buttonText.classList.remove('hidden');
    }
}

/**
 * Port Scanner Functions
 */
async function runPortScan() {
    let target = document.getElementById('scan-target').value.trim();
    const start = parseInt(document.getElementById('scan-start').value);
    const end = parseInt(document.getElementById('scan-end').value);
    const resultsDiv = document.getElementById('scan-results');
    const resultsBody = document.getElementById('scan-results-body');
    const errorDiv = document.getElementById('scan-error');
    const loadingSpan = document.getElementById('scan-loading');
    const buttonText = document.getElementById('scan-button-text');

    if (!target) {
        showError('scan-error', 'scan-error-message', 'Please enter a target');
        return;
    }

    // Extract hostname from URL if a full URL is provided
    if (target.startsWith('http://') || target.startsWith('https://')) {
        try {
            const url = new URL(target);
            target = url.hostname;
            // Update the input field to show the extracted hostname
            document.getElementById('scan-target').value = target;
        } catch (e) {
            showError('scan-error', 'scan-error-message', 'Invalid URL format');
            return;
        }
    }

    if (start > end) {
        showError('scan-error', 'scan-error-message', 'Start port must be <= end port');
        return;
    }

    // Show loading state
    loadingSpan.classList.remove('hidden');
    buttonText.classList.add('hidden');
    resultsDiv.classList.add('hidden');
    errorDiv.classList.add('hidden');

    try {
        const response = await fetch(`${API_BASE}/portscan`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                target: target,
                start: start,
                end: end,
            }),
        });

        if (!response.ok) {
            throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }

        const data = await response.json();
        displayScanResults(data);
        resultsDiv.classList.remove('hidden');
    } catch (error) {
        showError('scan-error', 'scan-error-message', `Error: ${error.message}`);
    } finally {
        loadingSpan.classList.add('hidden');
        buttonText.classList.remove('hidden');
    }
}

function displayScanResults(data) {
    const resultsBody = document.getElementById('scan-results-body');
    resultsBody.innerHTML = '';

    if (!data.results || data.results.length === 0) {
        resultsBody.innerHTML = '<tr><td colspan="3" class="px-4 py-3 text-center text-slate-400">No open ports found</td></tr>';
        return;
    }

    data.results.forEach(result => {
        const row = document.createElement('tr');
        row.className = 'hover:bg-slate-800';
        row.innerHTML = `
            <td class="px-4 py-3 text-sm">${result.port}</td>
            <td class="px-4 py-3 text-sm">
                <span class="px-2 py-1 bg-green-600/20 text-green-400 rounded text-xs">${result.status}</span>
            </td>
            <td class="px-4 py-3 text-sm text-slate-400">${result.banner || '-'}</td>
        `;
        resultsBody.appendChild(row);
    });
}

/**
 * File System Functions
 */
async function fsCreate() {
    const path = document.getElementById('fs-path').value.trim();
    const content = document.getElementById('fs-content').value;

    if (!path) {
        showError('fs-error', 'fs-error-message', 'Please enter a file path');
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/fs/create`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                path: path,
                content: content || '',
            }),
        });

        if (!response.ok) {
            throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }

        const data = await response.text();
        showFSOutput(`File created successfully: ${data}`);
    } catch (error) {
        showError('fs-error', 'fs-error-message', `Error: ${error.message}`);
    }
}

async function fsWrite() {
    const path = document.getElementById('fs-path').value.trim();
    const content = document.getElementById('fs-content').value;

    if (!path) {
        showError('fs-error', 'fs-error-message', 'Please enter a file path');
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/fs/write`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                path: path,
                content: content,
            }),
        });

        if (!response.ok) {
            throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }

        const data = await response.text();
        showFSOutput(`File written successfully: ${data}`);
    } catch (error) {
        showError('fs-error', 'fs-error-message', `Error: ${error.message}`);
    }
}

async function fsRead() {
    const path = document.getElementById('fs-path').value.trim();

    if (!path) {
        showError('fs-error', 'fs-error-message', 'Please enter a file path');
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/fs/read?path=${encodeURIComponent(path)}`);

        if (!response.ok) {
            throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }

        const data = await response.text();
        document.getElementById('fs-content').value = data;
        showFSOutput(`File content:\n${data}`);
    } catch (error) {
        showError('fs-error', 'fs-error-message', `Error: ${error.message}`);
    }
}

function showFSOutput(message) {
    const outputDiv = document.getElementById('fs-output');
    const outputContent = document.getElementById('fs-output-content');
    outputContent.textContent = message;
    outputDiv.classList.remove('hidden');
}

/**
 * Process Monitor Functions
 */
function startProcessMonitor() {
    // Clear any existing interval
    stopProcessMonitor();

    // Load immediately
    loadProcessMonitor();

    // Set up auto-refresh every 3 seconds
    monitorInterval = setInterval(loadProcessMonitor, 3000);
}

function stopProcessMonitor() {
    if (monitorInterval) {
        clearInterval(monitorInterval);
        monitorInterval = null;
    }
}

async function loadProcessMonitor() {
    const loadingDiv = document.getElementById('monitor-loading');
    const contentDiv = document.getElementById('monitor-content');
    const errorDiv = document.getElementById('monitor-error');
    const processesBody = document.getElementById('monitor-processes-body');

    try {
        const response = await fetch(`${API_BASE}/monitor`);

        if (!response.ok) {
            throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }

        const data = await response.json();

        // Update system stats
        document.getElementById('load-avg').textContent = data.load_avg?.toFixed(2) || '-';
        document.getElementById('mem-used').textContent = data.mem_used || '-';
        document.getElementById('total-procs').textContent = data.total_processes || '-';

        // Update process table
        processesBody.innerHTML = '';
        if (data.processes && data.processes.length > 0) {
            data.processes.slice(0, 10).forEach(proc => {
                const row = document.createElement('tr');
                row.className = 'hover:bg-slate-800';
                row.innerHTML = `
                    <td class="px-4 py-3 text-sm">${proc.pid}</td>
                    <td class="px-4 py-3 text-sm">${proc.name}</td>
                    <td class="px-4 py-3 text-sm">${proc.cpu_percent?.toFixed(1) || '0.0'}%</td>
                    <td class="px-4 py-3 text-sm">${proc.mem_percent?.toFixed(1) || '0.0'}%</td>
                    <td class="px-4 py-3 text-sm">
                        <span class="px-2 py-1 bg-blue-600/20 text-blue-400 rounded text-xs">${proc.status || '-'}</span>
                    </td>
                `;
                processesBody.appendChild(row);
            });
        } else {
            processesBody.innerHTML = '<tr><td colspan="5" class="px-4 py-3 text-center text-slate-400">No processes found</td></tr>';
        }

        loadingDiv.classList.add('hidden');
        contentDiv.classList.remove('hidden');
        errorDiv.classList.add('hidden');
    } catch (error) {
        loadingDiv.classList.add('hidden');
        contentDiv.classList.add('hidden');
        showError('monitor-error', 'monitor-error-message', `Error: ${error.message}`);
    }
}

/**
 * Deadlock Detector Functions
 */
async function runDeadlockSimulation() {
    const resultsDiv = document.getElementById('deadlock-results');
    const errorDiv = document.getElementById('deadlock-error');
    const loadingSpan = document.getElementById('deadlock-loading');
    const buttonText = document.getElementById('deadlock-button-text');

    // Show loading state
    loadingSpan.classList.remove('hidden');
    buttonText.classList.add('hidden');
    resultsDiv.classList.add('hidden');
    errorDiv.classList.add('hidden');

    try {
        const response = await fetch(`${API_BASE}/deadlock`);

        if (!response.ok) {
            throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }

        const data = await response.json();
        displayDeadlockResults(data);
        resultsDiv.classList.remove('hidden');
    } catch (error) {
        showError('deadlock-error', 'deadlock-error-message', `Error: ${error.message}`);
    } finally {
        loadingSpan.classList.add('hidden');
        buttonText.classList.remove('hidden');
    }
}

function displayDeadlockResults(data) {
    // Display processes
    const processesDiv = document.getElementById('deadlock-processes');
    processesDiv.innerHTML = '';
    if (data.processes) {
        data.processes.forEach(proc => {
            const procDiv = document.createElement('div');
            procDiv.className = 'bg-slate-800 rounded p-2 border border-slate-700';
            procDiv.innerHTML = `
                <p class="font-medium">${proc.id}</p>
                <p class="text-xs text-slate-400">Holds: ${proc.holds?.join(', ') || 'none'}</p>
                <p class="text-xs text-slate-400">Waits: ${proc.waits_for?.join(', ') || 'none'}</p>
            `;
            processesDiv.appendChild(procDiv);
        });
    }

    // Display resources
    const resourcesDiv = document.getElementById('deadlock-resources');
    resourcesDiv.innerHTML = '';
    if (data.resources) {
        data.resources.forEach(res => {
            const resDiv = document.createElement('div');
            resDiv.className = 'bg-slate-800 rounded p-2 border border-slate-700';
            resDiv.innerHTML = `<p class="font-medium">${res.id}</p>`;
            resourcesDiv.appendChild(resDiv);
        });
    }

    // Display detection result
    const resultDiv = document.getElementById('deadlock-result-content');
    if (data.has_deadlock) {
        resultDiv.className = 'bg-red-900/50 border border-red-700 rounded-lg p-4';
        resultDiv.innerHTML = `
            <p class="text-red-300 font-semibold mb-2">❌ DEADLOCK DETECTED!</p>
            <p class="text-sm text-red-200">Cycle: ${data.cycle?.join(' → ') || 'Unknown'}</p>
        `;
    } else {
        resultDiv.className = 'bg-green-900/50 border border-green-700 rounded-lg p-4';
        resultDiv.innerHTML = `
            <p class="text-green-300 font-semibold">✅ NO DEADLOCK</p>
            <p class="text-sm text-green-200 mt-2">The system is in a safe state.</p>
        `;
    }
}

/**
 * Utility Functions
 */
function showError(errorDivId, errorMsgId, message) {
    const errorDiv = document.getElementById(errorDivId);
    const errorMsg = document.getElementById(errorMsgId);
    if (errorDiv && errorMsg) {
        errorMsg.textContent = message;
        errorDiv.classList.remove('hidden');
    }
}

// Cleanup on page unload
window.addEventListener('beforeunload', () => {
    stopProcessMonitor();
});


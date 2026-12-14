(() => {
    const body = document.getElementById('standings-users');
    const rows = Array.from(body.rows);
    const storageKey = 'algocode.deadline.pinnedUsers';
    const warning = document.getElementById('pin-storage-warning');
    let pinned = new Set();
    let navigationTimer;

    try {
        const saved = JSON.parse(localStorage.getItem(storageKey) || '[]');
        if (Array.isArray(saved)) {
            pinned = new Set(saved.filter(id => typeof id === 'string'));
        }
    } catch (error) {
        console.warn('Could not read pinned users:', error);
    }

    function renderPins() {
        const pinnedRows = [];
        const otherRows = [];
        for (const row of rows) {
            const isPinned = pinned.has(row.dataset.userId);
            row.classList.toggle('pinned', isPinned);
            row.classList.remove('pins-end');
            (isPinned ? pinnedRows : otherRows).push(row);
        }
        if (pinnedRows.length && otherRows.length) {
            pinnedRows[pinnedRows.length - 1].classList.add('pins-end');
        }
        body.append(...pinnedRows, ...otherRows);
    }

    for (const row of rows) {
        const link = row.querySelector('.person a');
        link.addEventListener('click', event => {
            // Keep normal navigation, but allow a second click to pin the row.
            if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey || event.detail === 0) {
                return;
            }
            event.preventDefault();
            clearTimeout(navigationTimer);
            if (event.detail === 1) {
                navigationTimer = setTimeout(() => location.assign(link.href), 500);
            }
        });
        row.addEventListener('dblclick', event => {
            if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) {
                return;
            }
            event.preventDefault();
            clearTimeout(navigationTimer);
            const id = row.dataset.userId;
            if (pinned.has(id)) {
                pinned.delete(id);
            } else {
                pinned.add(id);
            }
            try {
                localStorage.setItem(storageKey, JSON.stringify([...pinned]));
                warning.hidden = true;
            } catch (error) {
                warning.hidden = false;
                console.warn('Could not save pinned users:', error);
            }
            renderPins();
        });
    }

    renderPins();
})();

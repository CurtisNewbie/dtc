(function (root, factory) {
  var api = factory();
  if (typeof module === 'object' && module.exports) {
    module.exports = api;
  } else {
    root.TicketboxTicketLogic = api;
  }
})(typeof globalThis !== 'undefined' ? globalThis : this, function () {
  var OP_EQ = 'eq';
  var OP_DEL = 'del';
  var OP_INS = 'ins';
  var ACTION_EDIT = 'edit';
  var ACTION_RESTORE = 'restore';
  var TAB_TICKETS = 'tickets';
  var TAB_DELETED = 'deleted';
  var TAB_HOMES = 'homes';
  var TAB_REMOTE = 'remote';
  var REMOTE_REFRESH_LEAD_MS = 5000;
  var REMOTE_RETRY_MS = 5000;
  var REMOTE_DISABLED_HINT = 'Remote access is disabled while server.host is loopback. Set server.host to 0.0.0.0 and restart.';
  var REMOTE_NO_CANDIDATES_HINT = 'No LAN address is available for Remote access.';
  var REMOTE_SIGNED_OUT_MESSAGE = 'Remote session ended. Scan a new QR code from the local Ticketbox app.';
  var REMOTE_UNAUTHORIZED_STATUS = 401;
  var TRIGGER_EVENT = 'event';
  var TRIGGER_OPEN = 'open';
  var THEME_KEY = 'ticketbox.theme';
  var THEME_LIGHT = 'light';
  var THEME_DARK = 'dark';
  var STATUS_TONES = {
    draft: 'gray',
    ready: 'green',
    followed: 'blue',
    done: 'purple',
    closed: 'red'
  };
  var CONTEXT_LINES = 3;
  var DEFAULT_LIST_PAGE_SIZE = 10;
  var HOME_AUTOCOMPLETE_PAGE_SIZE = 10;
  var SPAWN_AGENT_OPTIONS = ['opencode'];
  var SPAWN_DEFAULT_AGENT = SPAWN_AGENT_OPTIONS[0];
  var IMAGE_PLACEHOLDER_PREFIX = '[image';
  var IMAGE_PLACEHOLDER_SUFFIX = ']';
  var IMAGE_PLACEHOLDER_DIGITS = '[1-9]\\d*';
  var FOCUS_TAG_BODY = 'BODY';
  var FOCUS_TAG_DIALOG = 'DIALOG';
  var CELL_KIND_SELECT = 'select';
  var CELL_KIND_TEXT = 'text';
  var CELL_KIND_STATUS = 'status';
  var CELL_KIND_TIME = 'time';
  var CELL_KIND_ACTIONS = 'actions';
  var COLUMN_KEY_TITLE = 'title';
  var TERMINAL_EDIT_ERRORS = [
    'VALIDATION_FAILED',
    'TICKET_NOT_FOUND',
    'TICKET_READ_ONLY',
    'TICKET_IMAGE_NOT_FOUND'
  ];
  var FIELDS = [
    { key: 'title', label: 'Title', multiline: false },
    { key: 'home', label: 'Home', multiline: false },
    { key: 'description', label: 'Description', multiline: true }
  ];
  var TICKET_TABLE_COLUMNS = [
    { key: 'select', label: '', field: null, kind: CELL_KIND_SELECT },
    { key: COLUMN_KEY_TITLE, label: 'Title', field: 'title', kind: CELL_KIND_TEXT },
    { key: 'status', label: 'Status', field: 'status', kind: CELL_KIND_STATUS },
    { key: 'home', label: 'Home', field: 'home', kind: CELL_KIND_TEXT },
    { key: 'updatedAt', label: 'Updated At', field: 'updatedAt', kind: CELL_KIND_TIME },
    { key: 'actions', label: 'Actions', field: null, kind: CELL_KIND_ACTIONS }
  ];

  function splitLines(text) {
    return text === '' ? [] : text.split('\n');
  }

  function lineOps(oldText, newText) {
    var a = splitLines(oldText);
    var b = splitLines(newText);
    var n = a.length;
    var m = b.length;
    var i;
    var j;
    var dp = new Array(n + 1);
    for (i = 0; i <= n; i++) {
      dp[i] = new Uint32Array(m + 1);
    }
    for (i = n - 1; i >= 0; i--) {
      for (j = m - 1; j >= 0; j--) {
        if (a[i] === b[j]) {
          dp[i][j] = dp[i + 1][j + 1] + 1;
        } else {
          dp[i][j] = dp[i + 1][j] >= dp[i][j + 1] ? dp[i + 1][j] : dp[i][j + 1];
        }
      }
    }
    var ops = [];
    i = 0;
    j = 0;
    while (i < n && j < m) {
      if (a[i] === b[j]) {
        ops.push({ type: OP_EQ, text: a[i], oldNo: i + 1, newNo: j + 1 });
        i++;
        j++;
      } else if (dp[i + 1][j] >= dp[i][j + 1]) {
        ops.push({ type: OP_DEL, text: a[i], oldNo: i + 1 });
        i++;
      } else {
        ops.push({ type: OP_INS, text: b[j], newNo: j + 1 });
        j++;
      }
    }
    while (i < n) {
      ops.push({ type: OP_DEL, text: a[i], oldNo: i + 1 });
      i++;
    }
    while (j < m) {
      ops.push({ type: OP_INS, text: b[j], newNo: j + 1 });
      j++;
    }
    return ops;
  }

  function hunks(ops) {
    var ranges = [];
    var i;
    for (i = 0; i < ops.length; i++) {
      if (ops[i].type === OP_EQ) {
        continue;
      }
      var start = Math.max(0, i - CONTEXT_LINES);
      var end = Math.min(ops.length - 1, i + CONTEXT_LINES);
      if (ranges.length > 0 && start <= ranges[ranges.length - 1].end + 1) {
        if (end > ranges[ranges.length - 1].end) {
          ranges[ranges.length - 1].end = end;
        }
      } else {
        ranges.push({ start: start, end: end });
      }
    }
    var oldSeen = 0;
    var newSeen = 0;
    var cursor = 0;
    function countOp(op) {
      if (op.oldNo != null) {
        oldSeen++;
      }
      if (op.newNo != null) {
        newSeen++;
      }
    }
    return ranges.map(function (range) {
      while (cursor < range.start) {
        countOp(ops[cursor]);
        cursor++;
      }
      var oldBefore = oldSeen;
      var newBefore = newSeen;
      var oldCount = 0;
      var newCount = 0;
      var firstOld = null;
      var firstNew = null;
      for (var k = range.start; k <= range.end; k++) {
        var op = ops[k];
        if (op.oldNo != null) {
          oldCount++;
          if (firstOld === null) {
            firstOld = op.oldNo;
          }
        }
        if (op.newNo != null) {
          newCount++;
          if (firstNew === null) {
            firstNew = op.newNo;
          }
        }
        countOp(op);
      }
      cursor = range.end + 1;
      return {
        start: range.start,
        end: range.end,
        header: '@@ -' + (firstOld === null ? oldBefore : firstOld) + ',' + oldCount +
          ' +' + (firstNew === null ? newBefore : firstNew) + ',' + newCount + ' @@'
      };
    });
  }

  function fieldRows(field, oldText, newText) {
    if (!field.multiline) {
      return [
        { type: OP_DEL, text: oldText, oldNo: 1 },
        { type: OP_INS, text: newText, newNo: 1 }
      ];
    }
    var ops = lineOps(oldText, newText);
    var diffHunks = hunks(ops);
    var rows = [];
    diffHunks.forEach(function (hunk) {
      rows.push({ hunk: true, text: hunk.header });
      for (var i = hunk.start; i <= hunk.end; i++) {
        rows.push(ops[i]);
      }
    });
    return rows;
  }

  function saveAction(reviewOn, hasChanges, pending) {
    if (pending) {
      return 'ignore';
    }
    if (!reviewOn) {
      return hasChanges ? 'review' : 'noop';
    }
    return 'save';
  }

  function terminalEditError(code) {
    return TERMINAL_EDIT_ERRORS.indexOf(code) !== -1;
  }

  function editResponseApplies(sentEditedAt, currentEditedAt) {
    return typeof currentEditedAt === 'number' && currentEditedAt === sentEditedAt;
  }

  function editRequestResolvesPending(result) {
    return !!(result && (result.ok || result.terminal));
  }

  function diffToggleVisible(editable, hasChanges, reviewOn) {
    return !!editable && !!hasChanges && !reviewOn;
  }

  function saveButtonVisible(editable, hasChanges, reviewOn) {
    return !!editable && !!hasChanges && !reviewOn;
  }

  function readyButtonVisible(editable, status, reviewOn, nextStatuses) {
    return !!editable && status === 'draft' && !reviewOn &&
      Array.isArray(nextStatuses) && nextStatuses.indexOf('ready') !== -1;
  }

  function hasAgentAttachment(attachment) {
    return !!(attachment && typeof attachment === 'object');
  }

  function spawnControlVisible(status, restorable, agentAttachment) {
    return status === 'ready' && !restorable && !hasAgentAttachment(agentAttachment);
  }

  function spawnErrorMessage(err) {
    return err && err.message ? err.message : 'Spawn failed';
  }

  function agentAttachmentTooltip(agent, tmuxSession, tmuxWindow) {
    var parts = [];
    if (agent !== '') {
      parts.push(agent);
    }
    var tmux = '';
    if (tmuxSession !== '' && tmuxWindow !== '') {
      tmux = tmuxSession + ':' + tmuxWindow;
    } else if (tmuxSession !== '') {
      tmux = tmuxSession;
    } else if (tmuxWindow !== '') {
      tmux = tmuxWindow;
    }
    if (tmux !== '') {
      parts.push(tmux);
    }
    if (parts.length === 0) {
      parts.push('agent');
    }
    return parts.join(' \u00b7 ');
  }

  var SESSION_STATUS_PRESENTATION = {
    waiting: { tone: 'waiting', icon: 'alert', glyph: '!', highlight: true },
    working: { tone: 'working', icon: 'spinner', glyph: '', highlight: false },
    idle: { tone: 'idle', icon: 'dot', glyph: '', highlight: false },
    error: { tone: 'error', icon: 'cross', glyph: '\u00d7', highlight: false }
  };

  function sessionStatusPresentation(value) {
    if (typeof value !== 'string' || !Object.prototype.hasOwnProperty.call(SESSION_STATUS_PRESENTATION, value)) {
      return null;
    }
    var presentation = SESSION_STATUS_PRESENTATION[value];
    return {
      tone: presentation.tone,
      icon: presentation.icon,
      glyph: presentation.glyph,
      highlight: presentation.highlight
    };
  }

  function nonNegativeCount(value) {
    return typeof value === 'number' && isFinite(value) && value > 0 ? Math.floor(value) : 0;
  }

  function agentSummaryBarView(tab, data) {
    if (tab !== TAB_TICKETS) {
      return null;
    }
    if (!data || typeof data !== 'object' || !Array.isArray(data.states)) {
      return null;
    }
    var states = [];
    data.states.forEach(function (entry) {
      if (!entry || typeof entry !== 'object' || typeof entry.value !== 'string' || entry.value === '') {
        return;
      }
      var count = nonNegativeCount(entry.count);
      if (count === 0) {
        return;
      }
      var label = typeof entry.label === 'string' && entry.label !== '' ? entry.label : entry.value;
      var presentation = sessionStatusPresentation(entry.value) || { tone: 'gray', icon: '', glyph: '', highlight: false };
      states.push({
        value: entry.value,
        label: label,
        count: count,
        tone: presentation.tone,
        icon: presentation.icon,
        glyph: presentation.glyph,
        highlight: presentation.highlight,
        accessibleLabel: label + ': ' + count
      });
    });
    if (states.length === 0) {
      return null;
    }
    var attached = nonNegativeCount(data.attached);
    return {
      attached: attached,
      attachedLabel: attached + ' Agents Attached',
      attachedCaption: 'Agents Attached',
      states: states
    };
  }

  async function loadAgentSummary(tab, loadSummary) {
    if (tab !== TAB_TICKETS) {
      return null;
    }
    try {
      return await loadSummary();
    } catch (err) {
      console.warn('Failed to load Agent summary', err);
      return null;
    }
  }

  function agentSessionStatusView(attachment, deleted) {
    if (deleted || !attachment || typeof attachment !== 'object' || attachment.running !== true) {
      return {
        visible: false,
        kind: 'none',
        value: '',
        label: '',
        tone: '',
        icon: '',
        glyph: '',
        accessibleLabel: '',
        tooltip: ''
      };
    }
    var agent = typeof attachment.agent === 'string' ? attachment.agent : '';
    var tmuxSession = typeof attachment.tmuxSession === 'string' ? attachment.tmuxSession : '';
    var tmuxWindow = typeof attachment.tmuxWindow === 'string' ? attachment.tmuxWindow : '';
    var baseTooltip = agentAttachmentTooltip(agent, tmuxSession, tmuxWindow);
    var status = typeof attachment.sessionStatus === 'string' ? attachment.sessionStatus : '';
    var presentation = sessionStatusPresentation(status);
    if (!presentation) {
      return {
        visible: true,
        kind: 'attached',
        value: '',
        label: 'Agent Attached',
        tone: '',
        icon: '',
        glyph: '',
        accessibleLabel: 'Agent Attached',
        tooltip: baseTooltip
      };
    }
    var label = typeof attachment.sessionStatusLabel === 'string' && attachment.sessionStatusLabel !== ''
      ? attachment.sessionStatusLabel
      : status;
    return {
      visible: true,
      kind: 'pill',
      value: status,
      label: label,
      tone: presentation.tone,
      icon: presentation.icon,
      glyph: presentation.glyph,
      accessibleLabel: label,
      tooltip: label + ' \u00b7 ' + baseTooltip
    };
  }

  function agentAttachmentView(attachment) {
    if (!attachment || typeof attachment !== 'object') {
      return {
        visible: false,
        agent: '',
        tmuxSession: '',
        tmuxWindow: '',
        running: false,
        stateLabel: '',
        tooltip: '',
        showButtonVisible: false
      };
    }
    var running = attachment.running === true;
    var agent = typeof attachment.agent === 'string' ? attachment.agent : '';
    var tmuxSession = typeof attachment.tmuxSession === 'string' ? attachment.tmuxSession : '';
    var tmuxWindow = typeof attachment.tmuxWindow === 'string' ? attachment.tmuxWindow : '';
    var statusView = agentSessionStatusView(attachment, false);
    var stateLabel = 'Not Running';
    if (running) {
      stateLabel = statusView.kind === 'pill' ? statusView.label : 'Status Unavailable';
    }
    return {
      visible: true,
      agent: agent,
      tmuxSession: tmuxSession,
      tmuxWindow: tmuxWindow,
      running: running,
      stateLabel: stateLabel,
      tooltip: agentAttachmentTooltip(agent, tmuxSession, tmuxWindow),
      showButtonVisible: running
    };
  }

  function agentShowButtonState(attachment, pending) {
    var view = agentAttachmentView(attachment);
    return {
      visible: view.showButtonVisible,
      disabled: !!pending || !view.showButtonVisible
    };
  }

  function agentShowRequestAction(ticket, pending) {
    var state = agentShowButtonState(ticket && ticket.agentAttachment, pending);
    if (!state.visible || state.disabled) {
      return 'ignore';
    }
    return 'show';
  }

  function agentShowErrorMessage(err) {
    return err && err.message ? err.message : 'Show Agent failed';
  }

  function agentAttachmentsChangedTicketIds(data) {
    var payload = data;
    if (typeof data === 'string') {
      try {
        payload = JSON.parse(data);
      } catch (e) {
        console.warn('Failed to parse agent-attachments-changed event data', e);
        return [];
      }
    }
    if (!payload || typeof payload !== 'object' || !Array.isArray(payload.ticketIds)) {
      return [];
    }
    return payload.ticketIds.filter(function (id) {
      return typeof id === 'string' && id !== '';
    });
  }

  function spawnRequestAction(ticket, pending) {
    if (pending || !ticket || !spawnControlVisible(ticket.status, ticket.restorable, ticket.agentAttachment)) {
      return 'ignore';
    }
    return 'spawn';
  }

  function spawnPayload(ticketIds, agent) {
    return {
      ticketIds: Array.isArray(ticketIds) ? ticketIds.slice() : [],
      agent: typeof agent === 'string' && agent !== '' ? agent : SPAWN_DEFAULT_AGENT
    };
  }

  function spawnHomeKey(home) {
    return typeof home === 'string' ? home.trim().toLowerCase() : '';
  }

  function spawnSelectionState(tickets, selectedIds) {
    var list = Array.isArray(tickets) ? tickets : [];
    var ids = Array.isArray(selectedIds) ? selectedIds : [];
    var homeKey = null;
    var i;
    var j;
    for (i = 0; i < ids.length && homeKey === null; i++) {
      for (j = 0; j < list.length; j++) {
        var item = list[j];
        if (item && item.id === ids[i] && spawnControlVisible(item.status, item.restorable, item.agentAttachment)) {
          homeKey = spawnHomeKey(item.home);
          break;
        }
      }
    }
    if (homeKey === null) {
      return { ids: [], homeKey: null };
    }
    var kept = [];
    list.forEach(function (ticket) {
      if (!ticket || ids.indexOf(ticket.id) === -1) {
        return;
      }
      if (!spawnControlVisible(ticket.status, ticket.restorable, ticket.agentAttachment)) {
        return;
      }
      if (spawnHomeKey(ticket.home) === homeKey) {
        kept.push(ticket.id);
      }
    });
    return { ids: kept, homeKey: homeKey };
  }

  function pruneSpawnSelection(tickets, selectedIds) {
    return spawnSelectionState(tickets, selectedIds).ids;
  }

  function spawnRowSelection(ticket, tickets, selectedIds) {
    if (!ticket || !spawnControlVisible(ticket.status, ticket.restorable, ticket.agentAttachment)) {
      return { visible: false, checked: false, disabled: false };
    }
    var state = spawnSelectionState(tickets, selectedIds);
    var checked = state.ids.indexOf(ticket.id) !== -1;
    var disabled = !checked && state.homeKey !== null && spawnHomeKey(ticket.home) !== state.homeKey;
    return { visible: true, checked: checked, disabled: disabled };
  }

  function spawnSelectedLabel(count) {
    var n = Number(count) || 0;
    return n > 0 ? 'Spawn selected (' + n + ')' : '';
  }

  function spawnHomeFilterValue(home, options) {
    var key = typeof home === 'string' ? home.trim().toLowerCase() : '';
    if (key === '' || !Array.isArray(options)) {
      return null;
    }
    var i;
    for (i = 0; i < options.length; i++) {
      var option = options[i];
      if (!option || typeof option.value !== 'string' || option.value.trim() === '') {
        continue;
      }
      if (option.value.trim().toLowerCase() === key) {
        return option.value;
      }
    }
    return null;
  }

  function fieldsMatch(fields, saved) {
    return fields.title === saved.title &&
      fields.home === saved.home &&
      fields.description === saved.description;
  }

  function statusChangeOutcome(fields, saved) {
    return fieldsMatch(fields, saved) ? 'close' : 'stay';
  }

  function rowActions(ticket, deleted) {
    if (deleted) {
      return ticket && ticket.restorable ? [ACTION_RESTORE] : [];
    }
    return [ACTION_EDIT];
  }

  function formatTime(value) {
    return new Date(value).toLocaleString();
  }

  function formatShortTime(value, now) {
    var date = new Date(value);
    if (isNaN(date.getTime())) {
      return formatTime(value);
    }
    var options = { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' };
    var reference = now === undefined ? new Date() : new Date(now);
    if (date.getFullYear() !== reference.getFullYear()) {
      options.year = 'numeric';
    }
    return date.toLocaleString(undefined, options);
  }

  function shortRecordId(recordId) {
    var value = typeof recordId === 'string' ? recordId : '';
    return value.length > 8 ? value.slice(value.length - 8) : value;
  }

  function titleTooltip(title, recordId) {
    var text = typeof title === 'string' ? title : '';
    var suffix = shortRecordId(recordId);
    if (suffix === '') {
      return text;
    }
    return text === '' ? suffix : text + ' \u00b7 ' + suffix;
  }

  function unreadBadgeView(count) {
    var n = typeof count === 'number' && isFinite(count) && count > 0 ? Math.floor(count) : 0;
    return { visible: n > 0, count: n };
  }

  function statusGroups(tickets, statuses) {
    var list = Array.isArray(tickets) ? tickets : [];
    var metadata = Array.isArray(statuses) ? statuses : [];
    var buckets = {};
    var order = [];
    metadata.forEach(function (status) {
      if (!status || typeof status.value !== 'string') {
        return;
      }
      if (!Object.prototype.hasOwnProperty.call(buckets, status.value)) {
        buckets[status.value] = [];
        order.push(status.value);
      }
    });
    list.forEach(function (ticket) {
      var status = ticket && typeof ticket.status === 'string' ? ticket.status : '';
      if (!Object.prototype.hasOwnProperty.call(buckets, status)) {
        buckets[status] = [];
        order.push(status);
      }
      buckets[status].push(ticket);
    });
    var groups = [];
    order.forEach(function (status) {
      var items = buckets[status];
      if (items.length === 0) {
        return;
      }
      groups.push({ status: status, tickets: items, count: items.length });
    });
    return groups;
  }

  function ticketTableRow(ticket, deleted) {
    var source = ticket && typeof ticket === 'object' ? ticket : {};
    return TICKET_TABLE_COLUMNS.map(function (column) {
      var cell = {
        key: column.key,
        kind: column.kind,
        value: column.field === null ? null : source[column.field]
      };
      if (column.key === COLUMN_KEY_TITLE) {
        cell.tooltip = titleTooltip(source.title, source.id);
        cell.unreadBadge = unreadBadgeView(deleted ? 0 : source.unreadCommentCount);
        var statusView = agentSessionStatusView(source.agentAttachment, deleted);
        cell.agentStatus = statusView.visible ? statusView : null;
      }
      return cell;
    });
  }

  function ticketListUrl(tab, page, size, keyword, statuses, home) {
    var params = new URLSearchParams();
    params.set('page', page);
    params.set('size', size);
    var q = typeof keyword === 'string' ? keyword.trim() : '';
    if (q !== '') {
      params.set('q', q);
    }
    var selectedHome = typeof home === 'string' ? home.trim() : '';
    if (selectedHome !== '') {
      params.set('home', selectedHome);
    }
    (Array.isArray(statuses) ? statuses : []).forEach(function (status) {
      params.append('status', status);
    });
    var endpoint = tab === TAB_DELETED ? '/ticket/deleted' : '/ticket/list';
    return endpoint + '?' + params.toString();
  }

  function ticketFiltersActive(keyword, statuses, home) {
    var q = typeof keyword === 'string' ? keyword.trim() : '';
    var picked = Array.isArray(statuses) ? statuses : [];
    var selectedHome = typeof home === 'string' ? home.trim() : '';
    return q !== '' || picked.length > 0 || selectedHome !== '';
  }

  function resetTicketFilters() {
    return { keyword: '', statuses: [], home: '' };
  }

  function ticketSearchPlaceholder(home) {
    return typeof home === 'string' && home.trim() !== ''
      ? 'Search title, description'
      : 'Search title, home, description';
  }

  function resolveTheme(stored) {
    return stored === THEME_DARK ? THEME_DARK : THEME_LIGHT;
  }

  function toggleTheme(theme) {
    return resolveTheme(theme) === THEME_DARK ? THEME_LIGHT : THEME_DARK;
  }

  function themeLabel(theme) {
    return resolveTheme(theme) === THEME_DARK ? 'Light Mode' : 'Dark Mode';
  }

  function autoRefreshEligible(tab, trigger) {
    if (tab !== TAB_TICKETS) {
      return false;
    }
    return trigger === TRIGGER_EVENT || trigger === TRIGGER_OPEN;
  }

  function refreshErrorVisible(quiet) {
    return !quiet;
  }

  function backdropCloseEligible(pressTarget, releaseTarget, dialog) {
    return !!dialog && pressTarget === dialog && releaseTarget === dialog;
  }

  function createDialogStack(env) {
    var stack = [];
    var scrollY = null;

    function prune() {
      for (var i = stack.length - 1; i >= 0; i--) {
        if (!stack[i].open) {
          stack.splice(i, 1);
        }
      }
    }

    function topmost() {
      prune();
      return stack.length > 0 ? stack[stack.length - 1] : null;
    }

    function sync() {
      prune();
      var top = topmost();
      if (top) {
        if (scrollY === null) {
          scrollY = env.getScrollY();
        }
        env.lock();
        return;
      }
      env.unlock();
      if (scrollY !== null) {
        var y = scrollY;
        scrollY = null;
        env.scrollTo(y);
      }
    }

    return {
      show: function (dialog) {
        if (!dialog.open) {
          dialog.showModal();
          stack.push(dialog);
        }
        sync();
      },
      close: function (dialog) {
        if (dialog.open) {
          dialog.close();
        }
        sync();
      },
      sync: sync,
      topmost: topmost
    };
  }

  function dialogBlocksCancel(dialogId, pending) {
    var state = pending || {};
    if (dialogId === 'home-option-dialog') {
      return !!state.homeOptionPending;
    }
    if (dialogId === 'create-dialog') {
      return !!state.createSubmitPending;
    }
    if (dialogId === 'edit-dialog') {
      return !!(state.ticketSavePending || state.viewActionPending);
    }
    if (dialogId === 'view-dialog') {
      return !!state.viewActionPending;
    }
    return false;
  }

  function escapeKeyAction(isEscape, handled, dialogOpen, blocksCancel) {
    if (!isEscape) {
      return 'ignore';
    }
    if (handled || !dialogOpen || blocksCancel) {
      return 'consume';
    }
    return 'close';
  }

  function creatableStatusOptions(statuses) {
    if (!Array.isArray(statuses)) {
      return [];
    }
    return statuses.filter(function (status) {
      return status && status.creatable;
    });
  }

  function defaultNewTicketStatus(statuses) {
    var options = creatableStatusOptions(statuses);
    for (var i = 0; i < options.length; i++) {
      if (options[i].default) {
        return options[i].value;
      }
    }
    return options.length > 0 && typeof options[0].value === 'string' ? options[0].value : '';
  }

  function statusTone(value) {
    return Object.prototype.hasOwnProperty.call(STATUS_TONES, value) ? STATUS_TONES[value] : 'gray';
  }

  function commentPanel(comments) {
    if (!Array.isArray(comments) || comments.length === 0) {
      return { visible: false, items: [] };
    }
    return {
      visible: true,
      items: comments.map(function (comment) {
        return {
          time: formatTime(comment.time),
          content: comment.content == null ? '' : String(comment.content)
        };
      })
    };
  }

  async function loadTicketComments(ticketId, loadComments, markRead, isCurrent, render, deleted) {
    var data = await loadComments(ticketId);
    if (!isCurrent()) {
      return { loaded: false, marked: false };
    }
    render(data && data.comments);
    if (deleted) {
      return { loaded: true, marked: false };
    }
    await markRead(ticketId);
    return { loaded: true, marked: true };
  }

  function homeOptionSearchKeyword(value) {
    return typeof value === 'string' ? value.trim() : '';
  }

  function homeOptionSearchEligible(value) {
    return homeOptionSearchKeyword(value) !== '';
  }

  function homeOptionListUrl(page, size, keyword) {
    var params = new URLSearchParams();
    params.set('page', page);
    params.set('size', size);
    var q = homeOptionSearchKeyword(keyword);
    if (q !== '') {
      params.set('q', q);
    }
    return '/home-option/list?' + params.toString();
  }

  function homeOptionListData(data) {
    var d = data && typeof data === 'object' ? data : {};
    return {
      page: d.page > 0 ? d.page : 1,
      size: d.size > 0 ? d.size : 0,
      total: typeof d.total === 'number' ? d.total : 0,
      maxNameLen: d.maxNameLen > 0 ? d.maxNameLen : 0,
      homeOptions: Array.isArray(d.homeOptions) ? d.homeOptions : []
    };
  }

  function homeOptionRenameConfirm(oldName, newName) {
    return {
      title: 'Rename Home Option',
      message: 'Rename "' + oldName + '" to "' + newName + '"? Only the saved Home Option changes; existing tickets keep their Home values.',
      okLabel: 'Rename'
    };
  }

  function homeOptionDeleteConfirm(name) {
    return {
      title: 'Delete Home Option',
      message: 'Delete "' + name + '"? It is hidden permanently and cannot be restored; existing tickets keep their Home values.',
      okLabel: 'Delete'
    };
  }

  function homeOptionTrim(value) {
    return typeof value === 'string' ? value.trim() : '';
  }

  function homeOptionPayload(id, name, absolutePath, extraPrompt) {
    var payload = {
      name: homeOptionTrim(name),
      absolutePath: homeOptionTrim(absolutePath),
      extraPrompt: homeOptionTrim(extraPrompt)
    };
    if (typeof id === 'string' && id !== '') {
      payload.id = id;
    }
    return payload;
  }

  function homeOptionFormUnchanged(entry, name, absolutePath, extraPrompt) {
    if (!entry) {
      return false;
    }
    return homeOptionTrim(name) === homeOptionTrim(entry.name) &&
      homeOptionTrim(absolutePath) === homeOptionTrim(entry.absolutePath) &&
      homeOptionTrim(extraPrompt) === homeOptionTrim(entry.extraPrompt);
  }

  function homeOptionAbsolutePath(entry) {
    return entry && typeof entry.absolutePath === 'string' ? entry.absolutePath : '';
  }

  function homeOptionExtraPrompt(entry) {
    return entry && typeof entry.extraPrompt === 'string' ? entry.extraPrompt : '';
  }

  function homeOptionCopyPrefill(entry) {
    return {
      name: '',
      absolutePath: homeOptionAbsolutePath(entry),
      extraPrompt: homeOptionExtraPrompt(entry)
    };
  }

  function homeAutocompleteUrl(keyword) {
    if (!homeOptionSearchEligible(keyword)) {
      return '';
    }
    return homeOptionListUrl(1, HOME_AUTOCOMPLETE_PAGE_SIZE, keyword);
  }

  function homeAutocompleteSuggestions(data) {
    var names = [];
    homeOptionListData(data).homeOptions.forEach(function (entry) {
      if (entry && typeof entry.name === 'string' && entry.name !== '') {
        names.push(entry.name);
      }
    });
    return names;
  }

  function homeFilterOptions(data) {
    var options = [{ value: '', label: 'All homes' }];
    homeAutocompleteSuggestions(data).forEach(function (name) {
      options.push({ value: name, label: name });
    });
    return options;
  }

  function reconcileHomeFilter(selected, options) {
    var current = typeof selected === 'string' ? selected : '';
    if (current === '' || !Array.isArray(options)) {
      return '';
    }
    for (var i = 0; i < options.length; i++) {
      if (options[i] && options[i].value === current) {
        return current;
      }
    }
    return '';
  }

  function homeAutocompleteKeyAction(key, activeIndex, count) {
    if (key === 'Escape') {
      return 'close';
    }
    if (!count || count <= 0) {
      return 'none';
    }
    if (key === 'ArrowDown') {
      return 'next';
    }
    if (key === 'ArrowUp') {
      return 'prev';
    }
    if (key === 'Enter' && activeIndex >= 0 && activeIndex < count) {
      return 'select';
    }
    return 'none';
  }

  function homeAutocompleteIndex(activeIndex, delta, count) {
    if (!count || count <= 0) {
      return -1;
    }
    if (activeIndex < 0) {
      return delta > 0 ? 0 : count - 1;
    }
    var next = activeIndex + delta;
    return (next % count + count) % count;
  }

  function homeAutocompleteSelected(suggestions, activeIndex) {
    if (!Array.isArray(suggestions) || activeIndex < 0 || activeIndex >= suggestions.length) {
      return '';
    }
    return typeof suggestions[activeIndex] === 'string' ? suggestions[activeIndex] : '';
  }

  function imageUrl(id) {
    return '/ticket/image?id=' + id;
  }

  function isPositiveInteger(value) {
    return typeof value === 'number' && isFinite(value) && value >= 1 && Math.floor(value) === value;
  }

  function escapeRegExp(value) {
    return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  var IMAGE_PLACEHOLDER_PATTERN = new RegExp(
    escapeRegExp(IMAGE_PLACEHOLDER_PREFIX) + '(' + IMAGE_PLACEHOLDER_DIGITS + ')' +
      escapeRegExp(IMAGE_PLACEHOLDER_SUFFIX),
    'g'
  );

  function imagePlaceholder(number) {
    if (!isPositiveInteger(number)) {
      return '';
    }
    return IMAGE_PLACEHOLDER_PREFIX + number + IMAGE_PLACEHOLDER_SUFFIX;
  }

  function imagePlaceholderLabels(images) {
    return ticketImages(images).map(function (image, index) {
      return imagePlaceholder(index + 1);
    });
  }

  function imageSelectionInsertion(start, end) {
    if (typeof start !== 'number' || !isFinite(start) || typeof end !== 'number' || !isFinite(end)) {
      return null;
    }
    return { start: start, end: end, inserted: 0 };
  }

  function insertImagePlaceholders(description, insertion, numbers) {
    var text = typeof description === 'string' ? description : '';
    var from = insertion && typeof insertion.start === 'number' && isFinite(insertion.start)
      ? insertion.start
      : text.length;
    var to = insertion && typeof insertion.end === 'number' && isFinite(insertion.end)
      ? insertion.end
      : from;
    from = Math.max(0, Math.min(text.length, from));
    to = Math.max(from, Math.min(text.length, to));
    var previous = insertion && typeof insertion.inserted === 'number' && insertion.inserted > 0
      ? insertion.inserted
      : 0;
    var tokens = [];
    (Array.isArray(numbers) ? numbers : [numbers]).forEach(function (number) {
      var token = imagePlaceholder(number);
      if (token !== '') {
        tokens.push(token);
      }
    });
    if (tokens.length === 0) {
      return { description: text, start: from, end: to, inserted: previous };
    }
    var inserted = (previous > 0 ? ' ' : '') + tokens.join(' ');
    var caret = from + inserted.length;
    return {
      description: text.slice(0, from) + inserted + text.slice(to),
      start: caret,
      end: caret,
      inserted: previous + tokens.length
    };
  }

  function insertNewline(text, start, end) {
    var value = typeof text === 'string' ? text : '';
    var from = typeof start === 'number' && isFinite(start) ? start : value.length;
    var to = typeof end === 'number' && isFinite(end) ? end : from;
    from = Math.max(0, Math.min(value.length, from));
    to = Math.max(from, Math.min(value.length, to));
    return {
      text: value.slice(0, from) + '\n' + value.slice(to),
      start: from + 1,
      end: from + 1
    };
  }

  function shouldRestoreDescriptionFocus(active, description, enqueueFocus) {
    if (!active) {
      return true;
    }
    if (description && active === description) {
      return true;
    }
    if (enqueueFocus != null && active === enqueueFocus) {
      return true;
    }
    var tag = typeof active.tagName === 'string' ? active.tagName.toUpperCase() : '';
    return tag === FOCUS_TAG_BODY || tag === FOCUS_TAG_DIALOG;
  }

  function matchesCtrlJ(event) {
    if (!event || typeof event.key !== 'string') {
      return false;
    }
    if (!event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) {
      return false;
    }
    return event.key === 'j' || event.key === 'J';
  }

  function removeImagePlaceholder(description, number) {
    var text = typeof description === 'string' ? description : '';
    if (!isPositiveInteger(number)) {
      return text;
    }
    return text.replace(IMAGE_PLACEHOLDER_PATTERN, function (token, digits) {
      var tokenNumber = parseInt(digits, 10);
      if (tokenNumber === number) {
        return '';
      }
      if (tokenNumber > number) {
        return imagePlaceholder(tokenNumber - 1);
      }
      return token;
    });
  }

  function normalizeTicketImage(image) {
    if (!image || typeof image !== 'object') {
      return null;
    }
    if (typeof image.id !== 'string' || image.id === '') {
      return null;
    }
    return {
      id: image.id,
      filename: typeof image.filename === 'string' ? image.filename : '',
      contentType: typeof image.contentType === 'string' ? image.contentType : '',
      size: typeof image.size === 'number' && isFinite(image.size) ? image.size : 0,
      url: typeof image.url === 'string' && image.url !== '' ? image.url : imageUrl(image.id)
    };
  }

  function ticketImages(images) {
    if (!Array.isArray(images)) {
      return [];
    }
    var result = [];
    images.forEach(function (image) {
      var normalized = normalizeTicketImage(image);
      if (normalized) {
        result.push(normalized);
      }
    });
    return result;
  }

  function addStagedImage(images, image) {
    var result = ticketImages(images);
    var normalized = normalizeTicketImage(image);
    if (normalized) {
      result.push(normalized);
    }
    return result;
  }

  function removeStagedImage(images, id) {
    return ticketImages(images).filter(function (image) {
      return image.id !== id;
    });
  }

  function removeStagedImageWithPlaceholder(description, images, id) {
    var list = ticketImages(images);
    var index = -1;
    for (var i = 0; i < list.length; i++) {
      if (list[i].id === id) {
        index = i;
        break;
      }
    }
    var text = typeof description === 'string' ? description : '';
    if (index < 0) {
      return { description: text, images: list };
    }
    return {
      description: removeImagePlaceholder(text, index + 1),
      images: removeStagedImage(list, id)
    };
  }

  function unsavedEditImages(images, imageIds) {
    var list = ticketImages(images);
    var byId = {};
    list.forEach(function (image) {
      if (!Object.prototype.hasOwnProperty.call(byId, image.id)) {
        byId[image.id] = image;
      }
    });
    var orderedIds = [];
    var seenIds = {};
    if (Array.isArray(imageIds)) {
      imageIds.forEach(function (id) {
        if (typeof id !== 'string' || id === '' || seenIds[id]) {
          return;
        }
        seenIds[id] = true;
        orderedIds.push(id);
      });
    }
    if (orderedIds.length > 0) {
      return orderedIds.map(function (id) {
        if (Object.prototype.hasOwnProperty.call(byId, id)) {
          return byId[id];
        }
        return { id: id, filename: '', contentType: '', size: 0, url: imageUrl(id) };
      });
    }
    var result = [];
    var seen = {};
    list.forEach(function (image) {
      if (seen[image.id]) {
        return;
      }
      seen[image.id] = true;
      result.push(image);
    });
    return result;
  }

  function unsavedEditImageData(images) {
    var list = unsavedEditImages(images, null);
    return {
      imageIds: list.map(function (image) { return image.id; }),
      images: list
    };
  }

  function stagedImageIds(images) {
    return ticketImages(images).map(function (image) {
      return image.id;
    });
  }

  function imageUploadInFlight(pending) {
    return typeof pending === 'number' && isFinite(pending) && pending > 0;
  }

  function saveEligible(uploadPending, savePending) {
    return !imageUploadInFlight(uploadPending) && !savePending;
  }

  function imageEditingEligible(editable, pending) {
    return !!editable && !imageUploadInFlight(pending);
  }

  function newTicketUnsavedEditEligible(title, images) {
    var trimmedTitle = typeof title === 'string' ? title.trim() : '';
    return trimmedTitle !== '' || ticketImages(images).length > 0;
  }

  function clipboardFiles(dt) {
    if (!dt) {
      return [];
    }
    var files = [];
    if (dt.items && dt.items.length) {
      for (var i = 0; i < dt.items.length; i++) {
        var item = dt.items[i];
        if (!item || item.kind !== 'file') {
          continue;
        }
        var file = item.getAsFile ? item.getAsFile() : null;
        if (file) {
          files.push(file);
        }
      }
    }
    if (files.length === 0 && dt.files && dt.files.length) {
      for (var j = 0; j < dt.files.length; j++) {
        if (dt.files[j]) {
          files.push(dt.files[j]);
        }
      }
    }
    return files;
  }

  function ticketImagesEqual(a, b) {
    var left = stagedImageIds(a);
    var right = stagedImageIds(b);
    if (left.length !== right.length) {
      return false;
    }
    for (var i = 0; i < left.length; i++) {
      if (left[i] !== right[i]) {
        return false;
      }
    }
    return true;
  }

  function imageChanges(base, current) {
    var baseList = ticketImages(base);
    var currentList = ticketImages(current);
    var baseIds = {};
    var currentIds = {};
    baseList.forEach(function (image) { baseIds[image.id] = true; });
    currentList.forEach(function (image) { currentIds[image.id] = true; });
    return {
      added: currentList.filter(function (image) { return !baseIds[image.id]; }),
      removed: baseList.filter(function (image) { return !currentIds[image.id]; })
    };
  }

  function imageFlow(config, hooks) {
    return {
      state: config.state,
      syncSaveState: config.syncSaveState,
      render: function () {
        config.render();
      },
      canEnqueue: function () {
        var editable = config.editable ? config.editable() : true;
        return imageEditingEligible(editable, config.state.pending);
      },
      captureInsertion: function () {
        return hooks.captureInsertion();
      },
      restoreFocus: function (task) {
        hooks.restoreFocus(task);
      },
      reset: function (images) {
        var state = config.state;
        state.generation++;
        state.pending = 0;
        state.queue = [];
        state.running = false;
        hooks.resetFileInput();
        config.setImages(ticketImages(images));
        config.render();
        config.syncSaveState();
      },
      onUploaded: function (image, task) {
        var images = addStagedImage(config.getImages(), image);
        config.setImages(images);
        hooks.insertPlaceholder(images.length, task);
        config.render();
        hooks.clearError();
        config.onChanged();
      },
      onError: function (err) {
        hooks.showError(err && err.message ? err.message : 'Upload failed');
      }
    };
  }

  function remoteCandidates(status) {
    if (!status || !Array.isArray(status.candidates)) {
      return [];
    }
    var result = [];
    status.candidates.forEach(function (candidate) {
      if (typeof candidate === 'string' && candidate && result.indexOf(candidate) === -1) {
        result.push(candidate);
      }
    });
    return result;
  }

  function remoteViewState(status) {
    if (!status || typeof status.local !== 'boolean') {
      return { visible: false, listening: false, enabled: false, disabled: true, hint: '', candidates: [] };
    }
    var candidates = remoteCandidates(status);
    if (!status.local) {
      return { visible: false, listening: false, enabled: false, disabled: true, hint: '', candidates: candidates };
    }
    var listening = status.remoteListening === true;
    if (!listening) {
      return { visible: true, listening: false, enabled: false, disabled: true, hint: REMOTE_DISABLED_HINT, candidates: candidates };
    }
    if (candidates.length === 0) {
      return { visible: true, listening: true, enabled: false, disabled: true, hint: REMOTE_NO_CANDIDATES_HINT, candidates: candidates };
    }
    return { visible: true, listening: true, enabled: status.enabled === true, disabled: false, hint: '', candidates: candidates };
  }

  function remoteSelectedBaseUrl(candidates, selected) {
    if (typeof selected === 'string' && selected && candidates.indexOf(selected) !== -1) {
      return selected;
    }
    return candidates.length > 0 ? candidates[0] : '';
  }

  function remoteLinkPayload(baseUrl) {
    return baseUrl ? { baseUrl: baseUrl } : {};
  }

  function remoteReissueNeeded(issuedBaseUrl, currentBaseUrl) {
    return issuedBaseUrl !== currentBaseUrl;
  }

  function remoteLinkUsedRefreshEligible(tab, view, signedOut) {
    return tab === TAB_REMOTE && !signedOut && !!view && view.visible === true && view.disabled === false && view.enabled === true;
  }

  function remoteAutoRefreshDelay(expiresAt, now) {
    if (typeof expiresAt !== 'number' || !isFinite(expiresAt)) {
      return null;
    }
    var delay = expiresAt - now - REMOTE_REFRESH_LEAD_MS;
    return delay > 0 ? delay : 0;
  }

  function remoteRemainingSeconds(expiresAt, now) {
    if (typeof expiresAt !== 'number' || !isFinite(expiresAt)) {
      return 0;
    }
    var ms = expiresAt - now;
    return ms > 0 ? Math.ceil(ms / 1000) : 0;
  }

  function formatRemoteCountdown(seconds) {
    if (typeof seconds !== 'number' || !isFinite(seconds) || seconds < 0) {
      seconds = 0;
    }
    var whole = Math.floor(seconds);
    var minutes = Math.floor(whole / 60);
    var rest = whole % 60;
    return minutes + ':' + (rest < 10 ? '0' : '') + rest;
  }

  function remoteSignOutVisible(status) {
    return !!status && status.local === false;
  }

  function remoteSessionRows(data) {
    var sessions = Array.isArray(data) ? data : (data && Array.isArray(data.sessions) ? data.sessions : []);
    var rows = [];
    sessions.forEach(function (session) {
      if (!session || typeof session.id !== 'string' || !session.id) {
        return;
      }
      var device = typeof session.userAgent === 'string' ? session.userAgent.trim() : '';
      var address = typeof session.remoteAddr === 'string' ? session.remoteAddr.trim() : '';
      rows.push({
        id: session.id,
        created: formatTime(session.createdAt),
        lastSeen: formatTime(session.lastSeenAt),
        device: device || 'Unknown Device',
        address: address || 'Unknown Address'
      });
    });
    return rows;
  }

  function remoteSessionTarget(session) {
    var device = session && typeof session.device === 'string' && session.device.trim() ? session.device.trim() : 'Unknown Device';
    var address = session && typeof session.address === 'string' && session.address.trim() ? session.address.trim() : 'Unknown Address';
    return device + ' at ' + address;
  }

  function remoteRevokeConfirm(session) {
    return {
      title: 'Revoke Remote Session',
      okLabel: 'Revoke',
      message: 'Revoke the Remote Session for ' + remoteSessionTarget(session) + '? That device loses access immediately.'
    };
  }

  function remoteRevokeAllConfirm(count) {
    var n = typeof count === 'number' && isFinite(count) && count > 0 ? Math.floor(count) : 0;
    var noun = n === 1 ? 'active Remote Session' : 'active Remote Sessions';
    return {
      title: 'Revoke All Remote Sessions',
      okLabel: 'Revoke All',
      message: 'Revoke all ' + n + ' ' + noun + '? Every remote device loses access immediately.'
    };
  }

  function remoteSignOutConfirm() {
    return {
      title: 'Sign Out',
      okLabel: 'Sign Out',
      message: 'Sign out this remote device? Its Remote Session is revoked and this device loses access immediately.'
    };
  }

  function remoteToggleConfirm(enabled) {
    if (enabled) {
      return {
        title: 'Enable Remote Access',
        okLabel: 'Enable',
        message: 'Allow Remote access on the local network? Remote devices need a One-time Link to sign in.'
      };
    }
    return {
      title: 'Disable Remote Access',
      okLabel: 'Disable',
      message: 'Disable Remote access? Every Remote Session is revoked and the active One-time Link is invalidated immediately.'
    };
  }

  function remoteAuthTransition(current, event) {
    var alreadySignedOut = !!(current && current.signedOut);
    var type = event && event.type;
    var triggered = type === 'sign-out' ||
      (type === 'request' && event.status === REMOTE_UNAUTHORIZED_STATUS) ||
      (type === 'event-error-probe' && event.status === REMOTE_UNAUTHORIZED_STATUS);
    var signedOut = alreadySignedOut || triggered;
    return {
      signedOut: signedOut,
      showNotice: signedOut,
      hideApp: signedOut,
      closeEvents: signedOut
    };
  }

  return {
    OP_EQ: OP_EQ,
    OP_DEL: OP_DEL,
    OP_INS: OP_INS,
    ACTION_EDIT: ACTION_EDIT,
    ACTION_RESTORE: ACTION_RESTORE,
    TAB_TICKETS: TAB_TICKETS,
    TAB_DELETED: TAB_DELETED,
    TAB_HOMES: TAB_HOMES,
    TAB_REMOTE: TAB_REMOTE,
    REMOTE_REFRESH_LEAD_MS: REMOTE_REFRESH_LEAD_MS,
    REMOTE_RETRY_MS: REMOTE_RETRY_MS,
    TRIGGER_EVENT: TRIGGER_EVENT,
    TRIGGER_OPEN: TRIGGER_OPEN,
    THEME_KEY: THEME_KEY,
    CONTEXT_LINES: CONTEXT_LINES,
    DEFAULT_LIST_PAGE_SIZE: DEFAULT_LIST_PAGE_SIZE,
    SPAWN_AGENT_OPTIONS: SPAWN_AGENT_OPTIONS,
    SPAWN_DEFAULT_AGENT: SPAWN_DEFAULT_AGENT,
    CELL_KIND_SELECT: CELL_KIND_SELECT,
    CELL_KIND_TEXT: CELL_KIND_TEXT,
    CELL_KIND_STATUS: CELL_KIND_STATUS,
    CELL_KIND_TIME: CELL_KIND_TIME,
    CELL_KIND_ACTIONS: CELL_KIND_ACTIONS,
    FIELDS: FIELDS,
    TICKET_TABLE_COLUMNS: TICKET_TABLE_COLUMNS,
    splitLines: splitLines,
    lineOps: lineOps,
    hunks: hunks,
    fieldRows: fieldRows,
    saveAction: saveAction,
    terminalEditError: terminalEditError,
    editResponseApplies: editResponseApplies,
    editRequestResolvesPending: editRequestResolvesPending,
    diffToggleVisible: diffToggleVisible,
    saveButtonVisible: saveButtonVisible,
    readyButtonVisible: readyButtonVisible,
    spawnControlVisible: spawnControlVisible,
    spawnErrorMessage: spawnErrorMessage,
    spawnRequestAction: spawnRequestAction,
    spawnPayload: spawnPayload,
    agentAttachmentView: agentAttachmentView,
    sessionStatusPresentation: sessionStatusPresentation,
    agentSummaryBarView: agentSummaryBarView,
    loadAgentSummary: loadAgentSummary,
    agentSessionStatusView: agentSessionStatusView,
    agentShowButtonState: agentShowButtonState,
    agentShowRequestAction: agentShowRequestAction,
    agentShowErrorMessage: agentShowErrorMessage,
    agentAttachmentsChangedTicketIds: agentAttachmentsChangedTicketIds,
    pruneSpawnSelection: pruneSpawnSelection,
    spawnRowSelection: spawnRowSelection,
    spawnSelectedLabel: spawnSelectedLabel,
    spawnHomeFilterValue: spawnHomeFilterValue,
    fieldsMatch: fieldsMatch,
    statusChangeOutcome: statusChangeOutcome,
    rowActions: rowActions,
    unreadBadgeView: unreadBadgeView,
    statusGroups: statusGroups,
    titleTooltip: titleTooltip,
    ticketTableRow: ticketTableRow,
    ticketListUrl: ticketListUrl,
    ticketFiltersActive: ticketFiltersActive,
    resetTicketFilters: resetTicketFilters,
    ticketSearchPlaceholder: ticketSearchPlaceholder,
    autoRefreshEligible: autoRefreshEligible,
    refreshErrorVisible: refreshErrorVisible,
    backdropCloseEligible: backdropCloseEligible,
    createDialogStack: createDialogStack,
    dialogBlocksCancel: dialogBlocksCancel,
    escapeKeyAction: escapeKeyAction,
    formatTime: formatTime,
    formatShortTime: formatShortTime,
    commentPanel: commentPanel,
    loadTicketComments: loadTicketComments,
    homeOptionSearchKeyword: homeOptionSearchKeyword,
    homeOptionSearchEligible: homeOptionSearchEligible,
    homeOptionListUrl: homeOptionListUrl,
    homeOptionListData: homeOptionListData,
    homeOptionRenameConfirm: homeOptionRenameConfirm,
    homeOptionDeleteConfirm: homeOptionDeleteConfirm,
    homeOptionPayload: homeOptionPayload,
    homeOptionFormUnchanged: homeOptionFormUnchanged,
    homeOptionAbsolutePath: homeOptionAbsolutePath,
    homeOptionExtraPrompt: homeOptionExtraPrompt,
    homeOptionCopyPrefill: homeOptionCopyPrefill,
    homeAutocompleteUrl: homeAutocompleteUrl,
    homeAutocompleteSuggestions: homeAutocompleteSuggestions,
    homeFilterOptions: homeFilterOptions,
    reconcileHomeFilter: reconcileHomeFilter,
    homeAutocompleteKeyAction: homeAutocompleteKeyAction,
    homeAutocompleteIndex: homeAutocompleteIndex,
    homeAutocompleteSelected: homeAutocompleteSelected,
    imageUrl: imageUrl,
    imagePlaceholder: imagePlaceholder,
    imagePlaceholderLabels: imagePlaceholderLabels,
    imageSelectionInsertion: imageSelectionInsertion,
    insertImagePlaceholders: insertImagePlaceholders,
    insertNewline: insertNewline,
    shouldRestoreDescriptionFocus: shouldRestoreDescriptionFocus,
    matchesCtrlJ: matchesCtrlJ,
    removeImagePlaceholder: removeImagePlaceholder,
    ticketImages: ticketImages,
    unsavedEditImages: unsavedEditImages,
    unsavedEditImageData: unsavedEditImageData,
    addStagedImage: addStagedImage,
    removeStagedImage: removeStagedImage,
    removeStagedImageWithPlaceholder: removeStagedImageWithPlaceholder,
    stagedImageIds: stagedImageIds,
    imageUploadInFlight: imageUploadInFlight,
    imageEditingEligible: imageEditingEligible,
    saveEligible: saveEligible,
    newTicketUnsavedEditEligible: newTicketUnsavedEditEligible,
    creatableStatusOptions: creatableStatusOptions,
    defaultNewTicketStatus: defaultNewTicketStatus,
    clipboardFiles: clipboardFiles,
    ticketImagesEqual: ticketImagesEqual,
    imageChanges: imageChanges,
    imageFlow: imageFlow,
    resolveTheme: resolveTheme,
    toggleTheme: toggleTheme,
    themeLabel: themeLabel,
    statusTone: statusTone,
    remoteViewState: remoteViewState,
    remoteSelectedBaseUrl: remoteSelectedBaseUrl,
    remoteLinkPayload: remoteLinkPayload,
    remoteReissueNeeded: remoteReissueNeeded,
    remoteAutoRefreshDelay: remoteAutoRefreshDelay,
    remoteRemainingSeconds: remoteRemainingSeconds,
    formatRemoteCountdown: formatRemoteCountdown,
    remoteSignOutVisible: remoteSignOutVisible,
    remoteSessionRows: remoteSessionRows,
    remoteRevokeConfirm: remoteRevokeConfirm,
    remoteRevokeAllConfirm: remoteRevokeAllConfirm,
    remoteSignOutConfirm: remoteSignOutConfirm,
    remoteToggleConfirm: remoteToggleConfirm,
    REMOTE_SIGNED_OUT_MESSAGE: REMOTE_SIGNED_OUT_MESSAGE,
    REMOTE_UNAUTHORIZED_STATUS: REMOTE_UNAUTHORIZED_STATUS,
    remoteAuthTransition: remoteAuthTransition,
    remoteLinkUsedRefreshEligible: remoteLinkUsedRefreshEligible
  };
});

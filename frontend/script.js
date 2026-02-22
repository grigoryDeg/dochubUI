// ===== CONFIG =====
const CONFIG = {
  API_BASE: "http://localhost:8080",
  TOAST_DURATION: 2000,
  ERROR_DURATION: 3000,
  leafContainers: ["system", "service", "db", "namespace", "message_broker", "kafka"],
  immutableKeys: ["system", "namespace", "service", "db", "message_broker", "kafka"],
  API_ENDPOINTS: {
    getTree: "/api/getTree",
    filesStatus: "/api/filesStatus",
    getComponent: "/api/getComponent",
    updateComponent: "/api/updateComponent",
    addComponent: "/api/addComponent",
    deleteComponent: "/api/deleteComponent",
    uploadTreeYaml: "/api/uploadTreeYaml",
    uploadContextsYaml: "/api/uploadContextsYaml",
    downloadTreeYaml: "/api/downloadTreeYaml",
    downloadContextsYaml: "/api/downloadContextsYaml",
    reloadFiles: "/api/reloadFiles"
  },
  FILES: [
    { id: "components.yaml", name: "components.yaml" },
    { id: "contexts_app.yaml", name: "contexts_app.yaml" }
  ]
};

const API_ROUTES = {
  "components.yaml": { upload: CONFIG.API_ENDPOINTS.uploadTreeYaml, download: CONFIG.API_ENDPOINTS.downloadTreeYaml },
  "contexts_app.yaml": { upload: CONFIG.API_ENDPOINTS.uploadContextsYaml, download: CONFIG.API_ENDPOINTS.downloadContextsYaml }
};

// ===== DOM ELEMENTS =====
const DOM = {
  uploadInput: document.getElementById("uploadFileInput"),
  treeStatus: document.getElementById("treeStatus"),
  uploadTreeBtn: document.getElementById("uploadTreeBtn"),
  downloadTreeBtn: document.getElementById("downloadTreeBtn"),
  editor: document.getElementById("editor"),
  editorTitle: document.getElementById("editorTitle"),
  saveBtn: document.getElementById("saveBtn"),
  modalOverlay: document.getElementById("modalOverlay"),
  modal: document.getElementById("modalOverlay").querySelector(".modal"),
  modalClose: document.getElementById("modalCloseX"),
  successToast: document.getElementById("successToast"),
  backendError: document.getElementById("backendError"),
  reloadTreeBtn: document.getElementById('reloadTreeBtn')
};

// ===== STATE =====
const STATE = {
  tree: {},
  activeRow: null,
  currentComponentPath: null,
  originalYaml: "",
  successTimer: null,
  errorTimer: null,
  modalMode: "upload",
  fileState: {},
  modal: {
    isDragging: false,
    startX: 0,
    startY: 0,
    startLeft: 0,
    startTop: 0
  }
};
// ===== UTILS =====

function isLeaf(v) {
  if (v && typeof v === "object") {
    const keys = Object.keys(v).filter(k => k !== "_value");
    return keys.length === 0;
  }
  return true;
}

function buildPath(pathArr) {
  return pathArr.join(".");
}

function canAddKey(parentObj, key, parentPath = "") {
  const { immutableKeys } = CONFIG;

  if (immutableKeys.includes(key) && key in parentObj) {
    alert(`Нельзя создать второй экземпляр "${key}" на этом уровне!`);
    return false;
  }

  const parentPathParts = parentPath ? parentPath.split('.') : [];

  if (immutableKeys.includes(key) && parentPathParts.includes(key)) {
    alert(`Нельзя создать "${key}" внутри другого "${key}"!`);
    return false;
  }

  return true;
}

// ===== NOTIFICATIONS =====

function showBackendError(msg = "Backend error") {
  const el = DOM.backendError;
  el.textContent = msg;
  el.classList.remove("hidden");
  if (STATE.errorTimer) clearTimeout(STATE.errorTimer);
  STATE.errorTimer = setTimeout(() => el.classList.add("hidden"), CONFIG.ERROR_DURATION);
}

function showSuccess(msg = "Успешно") {
  const el = DOM.successToast;
  el.textContent = msg;
  el.classList.remove("hidden");

  if (STATE.successTimer) clearTimeout(STATE.successTimer);
  STATE.successTimer = setTimeout(() => {
    el.classList.add("hidden");
  }, CONFIG.TOAST_DURATION);
}

// ===== API REQUESTS =====

async function apiCall(endpoint, options = {}) {
  const url = `${CONFIG.API_BASE}${endpoint}`;
  const defaultOptions = {
    method: "GET",
    headers: {
      "Content-Type": "application/json"
    }
  };

  const response = await fetch(url, { ...defaultOptions, ...options });

  if (!response.ok) {
    throw new Error(`API Error: ${endpoint}`);
  }

  return response;
}

async function updateComponent(path, yaml) {
  const res = await apiCall(CONFIG.API_ENDPOINTS.updateComponent, {
    method: "POST",
    body: JSON.stringify({ path, yaml })
  });

  const data = await res.json();
  if (!data.success) throw new Error("backend rejected updateComponent");

  return data;
}

// ===== EDITOR =====

DOM.editor.addEventListener("input", () => {
  if (!STATE.currentComponentPath) return;
  DOM.saveBtn.disabled = DOM.editor.value === STATE.originalYaml;
});

DOM.saveBtn.onclick = async () => {
  if (!STATE.currentComponentPath) return;

  try {
    await updateComponent(STATE.currentComponentPath, DOM.editor.value);
    STATE.originalYaml = DOM.editor.value;
    DOM.saveBtn.disabled = true;
    showSuccess("Компонент успешно обновлён");
  } catch (err) {
    console.error(err);
    showBackendError("Ошибка обновления компонента");
  }
};

// ===== FILES STATUS =====

async function fetchFilesStatus() {
  try {
    const res = await apiCall(CONFIG.API_ENDPOINTS.filesStatus);
    const data = await res.json();
    if (!data.success) throw new Error();

    STATE.fileState["components.yaml"] = !!data.componentsStatus;
    STATE.fileState["contexts_app.yaml"] = !!data.contextsStatus;

    renderModal();
    updateTreeInteractivity();
  } catch (e) {
    console.error("Ошибка получения статусов файлов", e);
    showBackendError("Ошибка получения статусов файлов");
  }
}

async function updateTreeStatusDot() {
  try {
    const res = await apiCall(CONFIG.API_ENDPOINTS.filesStatus);
    const data = await res.json();
    if (!data.success) throw new Error();

    const allLoaded =
      STATE.fileState["components.yaml"] &&
      STATE.fileState["contexts_app.yaml"];

    setTreeStatus(allLoaded ? "ok" : "error");
    updateTreeInteractivity();
    if (!allLoaded) {
      openModal("upload");
    }
  } catch (err) {
    console.error(err);
    setTreeStatus("error");
    showBackendError("Не удалось получить статус YAML");
    updateTreeInteractivity();
  }
}

// ===== TREE STATUS =====

function setTreeStatus(status) {
  DOM.treeStatus.className = "status-dot";

  if (status === "ok") DOM.treeStatus.classList.add("status-ok");
  if (status === "error") DOM.treeStatus.classList.add("status-error");
  if (status === "loading") DOM.treeStatus.classList.add("status-loading");
  updateAddRootBtnState();
}

// ===== FILE UPLOAD =====

function handleUploadClick(fileId) {
  DOM.uploadInput.dataset.fileId = fileId;
  DOM.uploadInput.click();
}

DOM.uploadInput.onchange = async () => {
  const file = DOM.uploadInput.files[0];
  if (!file) return;

  const fileId = DOM.uploadInput.dataset.fileId;
  if (!fileId) return;

  try {
    STATE.fileState[fileId] = false;
    renderModal();

    const form = new FormData();
    form.append("yaml_file", file);

    const res = await fetch(`${CONFIG.API_BASE}${API_ROUTES[fileId].upload}`, {
      method: "POST",
      body: form
    });

    if (!res.ok) throw new Error();

    const data = await res.json();
    if (!data.success) throw new Error();

    STATE.fileState[fileId] = true;
    renderModal();
    showSuccess(`Файл ${fileId} загружен`);

    await fetchFilesStatus();
    await updateTreeStatusDot();

    if (STATE.fileState["components.yaml"]) {
      await loadTree();
    }
  } catch (e) {
    console.error(e);
    showBackendError(`Ошибка загрузки ${fileId}`);
  } finally {
    DOM.uploadInput.value = "";
    delete DOM.uploadInput.dataset.fileId;
  }
};

// ===== MODAL UPLOAD/DOWNLOAD =====

function showModal() {
  DOM.modalOverlay.classList.add("show");
}

function hideModal() {
  DOM.modalOverlay.classList.remove("show");

  const onTransitionEnd = (e) => {
    if (e.target !== DOM.modalOverlay) return;

    DOM.modal.style.left = "";
    DOM.modal.style.top = "";
    DOM.modal.style.position = "";

    DOM.modalOverlay.removeEventListener("transitionend", onTransitionEnd);
  };

  DOM.modalOverlay.addEventListener("transitionend", onTransitionEnd);
}

DOM.modalClose.onclick = hideModal;

DOM.modalOverlay.onclick = (e) => {
  if (e.target === DOM.modalOverlay) hideModal();
};

DOM.modal.addEventListener("mousedown", (e) => {
  if (e.target === DOM.modalClose) return;

  STATE.modal.isDragging = true;
  STATE.modal.startX = e.clientX;
  STATE.modal.startY = e.clientY;

  const rect = DOM.modal.getBoundingClientRect();
  STATE.modal.startLeft = rect.left;
  STATE.modal.startTop = rect.top;

  DOM.modal.style.transition = "none";
  DOM.modal.style.position = "absolute";
});

document.addEventListener("mousemove", (e) => {
  if (!STATE.modal.isDragging) return;
  const dx = e.clientX - STATE.modal.startX;
  const dy = e.clientY - STATE.modal.startY;

  DOM.modal.style.left = STATE.modal.startLeft + dx + "px";
  DOM.modal.style.top = STATE.modal.startTop + dy + "px";
});

document.addEventListener("mouseup", () => {
  if (!STATE.modal.isDragging) return;
  STATE.modal.isDragging = false;
  DOM.modal.style.transition = "";
});

// ===== MODAL ACTIONS =====

DOM.uploadTreeBtn.onclick = () => openModal("upload");
DOM.downloadTreeBtn.onclick = () => openModal("download");

async function openModal(mode) {
  STATE.modalMode = mode;
  renderModal();

  document.getElementById("modalTitle").textContent =
    mode === "upload" ? "Загрузка YAML" : "Скачивание YAML";

  showModal();
  await fetchFilesStatus();
}

// ===== RENDER MODAL =====

function renderModal() {
  const body = document.getElementById("modalBody");
  body.innerHTML = "";

  CONFIG.FILES.forEach(file => {
    const row = document.createElement("div");
    row.className = "file-row";
    row.dataset.file = file.id;

    const name = document.createElement("div");
    name.className = "file-name";
    name.textContent = file.name;

    const actions = document.createElement("div");
    actions.className = "file-actions";

    const status = document.createElement("div");
    status.className = "status-dot";
    if (STATE.fileState[file.id]) status.classList.add("loaded");

    actions.appendChild(status);

    if (STATE.modalMode === "upload") {
      if (!STATE.fileState[file.id]) {
        const uploadBtn = document.createElement("span");
        uploadBtn.className = "file-btn";
        uploadBtn.textContent = "Загрузить";
        uploadBtn.onclick = () => handleUploadClick(file.id);
        actions.appendChild(uploadBtn);
      } else {
        const delBtn = document.createElement("span");
        delBtn.className = "file-btn danger";
        delBtn.textContent = "Удалить";
        delBtn.onclick = () => {
          STATE.fileState[file.id] = false;
          renderModal();
        };
        actions.appendChild(delBtn);
      }
    }

    if (STATE.modalMode === "download") {
      const dl = document.createElement("span");
      dl.className = "file-btn";
      dl.textContent = "Скачать";

      if (!STATE.fileState[file.id]) {
        dl.style.opacity = "0.4";
        dl.style.pointerEvents = "none";
      }

      dl.onclick = () => {
        if (!STATE.fileState[file.id]) return;
        downloadYaml(file.id, file.name);
      };
      actions.appendChild(dl);
    }

    const left = document.createElement("div");
    left.className = "file-left";

    left.appendChild(status);
    left.appendChild(name);

    row.append(left, actions);
    body.appendChild(row);
  });
}

// ===== DOWNLOAD =====

async function downloadYaml(fileId, fileName) {
  try {
    const res = await fetch(`${CONFIG.API_BASE}${API_ROUTES[fileId].download}`);
    if (!res.ok) throw new Error();

    const blob = await res.blob();
    const url = URL.createObjectURL(blob);

    const a = document.createElement("a");
    a.href = url;
    a.download = fileName;
    a.click();

    URL.revokeObjectURL(url);
  } catch {
    showBackendError(`Ошибка скачивания ${fileName}`);
  }
}

// ===== TREE & COMPONENTS API =====

async function loadTree() {
  try {
    const res = await apiCall(CONFIG.API_ENDPOINTS.getTree);
    if (!res.ok) throw new Error();
    STATE.tree = await res.json();
    redraw();
    const isEmpty = !STATE.tree || Object.keys(STATE.tree).length === 0;
    if (isEmpty) {
      setTreeStatus("error");
    }
  } catch {
    setTreeStatus("error");
    showBackendError();
    redraw();
  }
}

async function fetchComponent(path) {
  const res = await apiCall(CONFIG.API_ENDPOINTS.getComponent, {
    method: "POST",
    body: JSON.stringify({ path })
  });
  if (!res.ok) throw new Error("component fetch error");
  const data = await res.json();
  if (!data.success || !data.component || !data.component.found) throw new Error("component not found");
  return data.component.data;
}

async function addComponent(path) {
  const res = await apiCall(CONFIG.API_ENDPOINTS.addComponent, {
    method: "POST",
    body: JSON.stringify({ path })
  });
  if (!res.ok) throw new Error("addComponent failed");
  const data = await res.json();
  if (!data.success) throw new Error("backend rejected addComponent");
  return data.component;
}

async function deleteComponent(path) {
  const res = await apiCall(CONFIG.API_ENDPOINTS.deleteComponent, {
    method: "POST",
    body: JSON.stringify({ path })
  });
  if (!res.ok) throw new Error("deleteComponent failed");
  const data = await res.json();
  if (!data.success) throw new Error(data.error || "backend rejected deleteComponent");
  return data;
}

// ===== RENDER TREE =====

function renderNode(container, obj, parent, parentKey, path = []) {
  Object.entries(obj)
    .filter(([key]) => key !== "_value")
    .forEach(([key, value]) => {
      const currentPath = [...path, key];
      const fullPath = buildPath(currentPath);
      const node = document.createElement("div");
      node.className = "node";
      const row = document.createElement("div");
      row.className = "node-row";
      const name = document.createElement("span");
      name.textContent = key;
      const badge = document.createElement("span");
      badge.className = "badge";
      const isLeafElement = isLeaf(value);
      badge.textContent = isLeafElement ? "component" : "node";
      const tooltip = document.createElement("div");
      tooltip.className = "tooltip";
      tooltip.textContent = isLeafElement ? (typeof value === "string" ? value : value._value) : fullPath;
      row.append(name, badge, tooltip);
      const actions = document.createElement("div");
      actions.className = "actions";
      // ADD
      const isElementObject = value !== null && typeof value === "object" && !Array.isArray(value);
      if (isElementObject) {
        const add = document.createElement("div");
        add.className = "btn add";
        add.textContent = "+";
        add.onclick = async (e) => {
          e.stopPropagation();
          const k = prompt("Имя нового элемента");
          if (!k) return;
          if (!canAddKey(value, k, buildPath(currentPath))) return;
          const newPath = buildPath([...currentPath, k]);
          try {
            await addComponent(newPath);
            await loadTree();
            await updateTreeStatusDot();
          } catch (err) {
            console.error(err);
            showBackendError("Ошибка добавления компонента");
          }
        };
        actions.appendChild(add);
      }
      // DELETE
      if (!CONFIG.immutableKeys.includes(key)) {
        const del = document.createElement("div");
        del.className = "btn del";
        del.textContent = "×";
        del.onclick = async (e) => {
          e.stopPropagation();
          if (confirm(`Удалить "${key}" и всё внутри?`)) {
            try {
              const fullPath = buildPath([...currentPath]);
              await deleteComponent(fullPath);
              delete obj[key];
              redraw();
            } catch (err) {
              console.error("Delete error:", err);
              showBackendError(`Ошибка удаления: ${err.message}`);
            }
          }
        };
        actions.appendChild(del);
      }
      row.appendChild(actions);
      node.appendChild(row);
      container.appendChild(node);
      // YAML
      row.onclick = async () => {
        if (STATE.activeRow) STATE.activeRow.classList.remove("active");
        row.classList.add("active");
        STATE.activeRow = row;
        DOM.editorTitle.textContent = typeof value === "string" ? value : (value && value._value ? value._value : fullPath);
        DOM.editor.value = "Загрузка...";
        STATE.currentComponentPath = null;
        STATE.originalYaml = "";
        DOM.saveBtn.classList.add("hidden");
        DOM.saveBtn.disabled = true;
        try {
          const yaml = await fetchComponent(DOM.editorTitle.textContent);
          DOM.editor.value = yaml;
          STATE.originalYaml = yaml;
          STATE.currentComponentPath = DOM.editorTitle.textContent;
          DOM.saveBtn.classList.remove("hidden");
          DOM.saveBtn.disabled = true;
        } catch (err) {
          console.error(err);
          DOM.editor.value = "# Ошибка загрузки компонента";
          showBackendError("Ошибка загрузки компонента");
        }
      };
      if (isElementObject) {
        renderNode(node, value, obj, key, currentPath);
      }
    });
}

function redraw() {
  const tree = document.getElementById("tree");
  tree.innerHTML = "";
  renderNode(tree, STATE.tree, null, null, []);
}

// ===== UPDATE BUTTON STATES =====
const addRootBtn = document.getElementById("addRoot");
addRootBtn.classList.add("add-root");

function updateAddRootBtnState() {
  const isError = DOM.treeStatus.classList.contains("status-error");
  if (isError) {
    addRootBtn.disabled = true;
    addRootBtn.classList.add("disabled");
  } else {
    addRootBtn.disabled = false;
    addRootBtn.classList.remove("disabled");
  }
}

function updateReloadBtnState() {
  const isError = DOM.treeStatus.classList.contains("status-error");
  if (isError) {
    DOM.reloadTreeBtn.disabled = true;
    DOM.reloadTreeBtn.classList.add("disabled");
  } else {
    DOM.reloadTreeBtn.disabled = false;
    DOM.reloadTreeBtn.classList.remove("disabled");
  }
}

addRootBtn.onclick = async () => {
  if (addRootBtn.disabled) return;
  const name = prompt("Имя нового root");
  if (!name || STATE.tree[name]) return;
  try {
    await addComponent(name);
    await loadTree();
  } catch (err) {
    console.error(err);
    showBackendError("Ошибка добавления корневого элемента");
  }
};

// ===== INIT =====
window.addEventListener("DOMContentLoaded", async () => {
  try {
    const res = await apiCall(CONFIG.API_ENDPOINTS.filesStatus);
    if (!res.ok) throw new Error();
    const data = await res.json();
    if (!data.success) throw new Error();
    const allLoaded = data.componentsStatus && data.contextsStatus;
    DOM.treeStatus.className = "status-dot";
    if (data.componentsStatus) {
      await loadTree();
    }

    DOM.treeStatus.classList.add(
      allLoaded ? "status-ok" : "status-error"
    );

    if (!allLoaded) {
      showBackendError("Для полной работы необходимо загрузить оба YAML файла");
    }
    STATE.fileState["components.yaml"] = !!data.componentsStatus;
    STATE.fileState["contexts_app.yaml"] = !!data.contextsStatus;
  } catch (err) {
    console.error(err);
    DOM.treeStatus.className = "status-dot status-error";
    showBackendError("Не удалось получить статус YAML");
  }

  DOM.reloadTreeBtn.onclick = async () => {
    try {
      const res = await apiCall(CONFIG.API_ENDPOINTS.reloadFiles);
      const data = await res.json();

      if (data.success) {
        showSuccess("Файлы успешно перезагружены");
      } else {
        throw new Error("Reload failed");
      }
    } catch (err) {
      console.error("Reload error:", err);
      showBackendError("Ошибка перезагрузки файлов");
    }
  };
  Split(['#left', '#right'], {
    sizes: [35, 65],
    minSize: [300, 300],
    gutterSize: 6
  });
  updateAddRootBtnState();
  updateTreeInteractivity();
  updateReloadBtnState();

  requestAnimationFrame(() => {
    document.body.classList.remove("app-loading");
  });
});

function updateTreeInteractivity() {
  const tree = document.getElementById("tree");
  // contexts_app.yaml должен быть загружен для полной работы
  if (!STATE.fileState["components.yaml"] || !STATE.fileState["contexts_app.yaml"]) {
    tree.classList.add("disabled");
  } else {
    tree.classList.remove("disabled");
  }

  updateAddRootBtnState();
  updateReloadBtnState();
}



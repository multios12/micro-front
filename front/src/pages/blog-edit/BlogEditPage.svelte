<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import AdminHeader from "../../components/AdminHeader.svelte";
  import ConfirmDialog from "../../components/ConfirmDialog.svelte";
  import FlashMessage from "../../components/FlashMessage.svelte";
  import FormActionButtons from "../../components/FormActionButtons.svelte";
  import ImageUploader from "../../components/ImageUploader.svelte";
  import MDInput from "../../components/MDInput/index.svelte";
  import TitleImageTemplateSelector from "../../components/TitleImageTemplateSelector.svelte";
  import Toast from "../../components/Toast.svelte";
  import {
    buildBlogCategoryOptions,
    categoryOptionLabel,
    categorySelectionValue,
  } from "./category-options";
  import {
    createBlogEditLabels,
    resolveBlogEditMode,
    resolveBlogEditTargetId,
  } from "./logic";
  import {
    createBlog,
    createBlogPreview,
    deleteBlog,
    deleteBlogImage,
    ApiError,
    blogImageUploadPath,
    fetchBlogDetail,
    fetchBlogImages,
    fetchCategoryList,
    extractValidationFields,
    fetchTitleImageTemplates,
    publish,
    uploadBlogImage,
    updateBlog,
  } from "../../lib/admin-api";
  import type {
    CategoryApiItem,
    TitleImageTemplateApiItem,
  } from "../../lib/admin-api";
  import { refreshBlogCount } from "../../lib/blog-count";
  import {
    formatPublishedDate,
    normalizePublishedDateForSave,
    todayLocalDate,
  } from "../../lib/date-format";
  import {
    createBlogDraftController,
    type BlogDraft,
    type BlogDraftValues,
  } from "../../lib/blog-draft-controller";

  type BlogImageItem = {
    id: number;
    label: string;
    imageUrl: string;
    displayUrl: string;
    altText?: string;
  };

  export let blogId = "new";
  $: mode = resolveBlogEditMode(blogId);
  $: labels = createBlogEditLabels(blogId);

  let deleteOpen = false;
  let imageDeleteOpen = false;
  let loading = true;
  let saving = false;
  let publishing = false;
  let previewing = false;
  let deleting = false;
  let message = "";
  let messageTone: "success" | "warning" | "error" = "success";
  let validationFields: Record<string, string> = {};
  let toastOpen = false;
  let toastTitle = "";
  let toastMessage = "";
  let toastTone: "success" | "warning" | "error" = "error";
  let resolvedBlogId: number | null = null;
  let articleId = "";
  let title = "";
  let category = "";
  let parentCategory = "";
  let categories: CategoryApiItem[] = [];
  let categoriesLoading = true;
  let categoriesError = "";

  $: categoryOptions = buildBlogCategoryOptions(categories);
  $: selectedCategory = categorySelectionValue(parentCategory, category);
  $: currentCategoryMissing =
    selectedCategory !== "" &&
    !categoryOptions.some((option) => option.value === selectedCategory);

  const loadCategories = async () => {
    categoriesLoading = true;
    categoriesError = "";
    try {
      categories = (await fetchCategoryList()).items;
    } catch (err) {
      categoriesError =
        err instanceof Error
          ? err.message
          : "カテゴリ一覧の取得に失敗しました。";
    } finally {
      categoriesLoading = false;
    }
  };

  const selectCategory = (value: string) => {
    if (value === "") {
      parentCategory = "";
      category = "";
      return;
    }
    const option = categoryOptions.find((option) => option.value === value);
    if (option) {
      parentCategory = option.parentCategory;
      category = option.category;
    }
  };
  let publishedAt = "";
  let content = "";
  let status: "public" | "private" = "private";
  let titleImageTemplate = "diary";
  let titleImageTemplates: TitleImageTemplateApiItem[] = [];
  let headerTitle = "";
  let cancelHref = "";
  let showPublishButton = false;
  let showDeleteButton = false;
  let imageNote = "";
  let deleteMessage = "";
  let imageDeleteMessage = "";
  let lastLoadedBlogId = "";
  let imageDeleteTarget: BlogImageItem | null = null;
  let imageInsertRequest: {
    id: number;
    imageUrl: string;
    altText?: string;
  } | null = null;
  let imageInsertRequestSeq = 0;
  let blogImages: BlogImageItem[] = [];
  let draftRestoreOpen = false;
  let draftStatus: "" | "saving" | "saved" | "error" = "";
  let draftBaseUpdatedAt: string | undefined;
  let draftValuesSignature = "";
  let draftRestoreMessage = "";

  const scrollToTop = () => {
    window.scrollTo({ top: 0, behavior: "smooth" });
  };
  const showErrorToast = (text: string) => {
    toastTitle = "エラー";
    toastMessage = text;
    toastTone = "error";
    toastOpen = true;
  };
  const getTabFieldError = (index: number, key: "tab_label" | "tab_url") =>
    validationFields[`tabs[${index}].${key}`] ?? "";
  /** 現在開いている編集対象に対応するローカル下書きキーを返します。 */
  const getDraftKey = () => `blog:${mode === "new" ? "new" : blogId}`;
  /** 現在のフォーム入力値を下書きとして保存可能な形式に変換します。 */
  const getDraftValues = (): BlogDraftValues => ({
    title,
    category,
    parentCategory,
    publishedAt,
    content,
    status,
    titleImageTemplate,
  });
  /** ローカル下書きの値を編集フォームに復元します。 */
  const applyDraft = (draft: BlogDraft) => {
    ({ title, category, publishedAt, content, status, titleImageTemplate } =
      draft.values);
    parentCategory = draft.values.parentCategory ?? "";
  };
  const draftController = createBlogDraftController({
    getValues: getDraftValues,
    onRestoreAvailable: (hasServerConflict) => {
      draftRestoreMessage = hasServerConflict
        ? "サーバーの記事が更新されています。復元するとサーバー版とは異なる内容になります。"
        : "このブラウザに未保存の下書きがあります。";
      draftRestoreOpen = true;
    },
    onStatusChange: (status) => (draftStatus = status),
  });
  /** 復元確認中のローカル下書きを削除し、確認ダイアログを閉じます。 */
  const discardPendingDraft = async () => {
    await draftController.discardPendingDraft();
    draftRestoreOpen = false;
  };
  /** 復元確認中のローカル下書きをフォームへ反映し、確認ダイアログを閉じます。 */
  const restorePendingDraft = () => {
    const draft = draftController.restorePendingDraft();
    if (draft) {
      applyDraft(draft);
      draftBaseUpdatedAt = draft.baseUpdatedAt;
    }
    draftRestoreOpen = false;
  };
  const mapBlogImages = (
    items: Awaited<ReturnType<typeof fetchBlogImages>>["items"],
  ) =>
    items.map((image) => ({
      id: image.id,
      label: "URLをコピー",
      imageUrl: image.url,
      displayUrl: image.displayUrl,
      altText: image.alt_text,
    }));
  const getMarkdownImageRefs = (markdown: string) => {
    const pattern =
      /!\[[^\]]*]\((?:\/admin\/images\/)?(\d+)\/(\d+)\.jpg(?:\s+[^)]*)?\)/g;

    return [...markdown.matchAll(pattern)].map((match) => ({
      blogId: Number(match[1]),
      imageId: Number(match[2]),
      path: `${match[1]}/${match[2]}.jpg`,
    }));
  };
  const isMarkdownImageReferenced = (
    markdown: string,
    blogId: number,
    imageId: number,
  ) =>
    getMarkdownImageRefs(markdown).some(
      (ref) => ref.blogId === blogId && ref.imageId === imageId,
    );

  $: headerTitle = labels.headerTitle;
  $: cancelHref = labels.cancelHref;
  $: showPublishButton = mode === "blog";
  $: showDeleteButton = mode !== "new";
  $: imageNote = labels.imageNote;
  $: deleteMessage = labels.deleteMessage;
  $: if (blogId !== lastLoadedBlogId) {
    lastLoadedBlogId = blogId;
    void loadBlog();
  }
  $: {
    title;
    category;
    parentCategory;
    publishedAt;
    content;
    status;
    titleImageTemplate;
    draftValuesSignature = JSON.stringify(getDraftValues());
  }
  $: draftController.onValuesChanged(draftValuesSignature);

  const loadTitleImageTemplates = async () => {
    try {
      const resp = await fetchTitleImageTemplates();
      titleImageTemplates = resp.items;
    } catch {
      titleImageTemplates = [];
    }
  };

  const loadBlog = async () => {
    scrollToTop();
    loading = true;
    validationFields = {};
    toastOpen = false;
    imageInsertRequest = null;
    draftController.disable();
    draftBaseUpdatedAt = undefined;
    draftRestoreOpen = false;
    if (mode !== "about") void loadCategories();
    let targetId = Number.NaN;
    let canEditDraft = false;

    try {
      if (mode === "new") {
        resolvedBlogId = null;
        articleId = "new";
        title = "";
        category = "";
        parentCategory = "";
        publishedAt = todayLocalDate();
        content = "";
        status = "private";
        titleImageTemplate = "diary";
        blogImages = [];
        canEditDraft = true;
      } else {
        targetId = resolveBlogEditTargetId(blogId);
        if (!targetId || Number.isNaN(targetId)) {
          throw new Error(
            mode === "about"
              ? "about 記事のIDが不正です"
              : "記事のIDが不正です",
          );
        }

        resolvedBlogId = targetId;
        const detail = await fetchBlogDetail(targetId);
        applyBlog(detail);
        draftBaseUpdatedAt = detail.updated_at;
        canEditDraft = true;
        try {
          const images = await fetchBlogImages(targetId);
          blogImages = mapBlogImages(images.items);
        } catch {
          blogImages = [];
        }
      }

      await draftController.prepare(getDraftKey(), draftBaseUpdatedAt);
    } catch (err) {
      if (mode === "about" && err instanceof ApiError && err.status === 404) {
        resolvedBlogId = targetId;
        articleId = String(targetId);
        title = "";
        category = "";
        parentCategory = "";
        publishedAt = "";
        content = "";
        status = "private";
        titleImageTemplate = "diary";
        blogImages = [];
        canEditDraft = true;
        await draftController.prepare(getDraftKey(), draftBaseUpdatedAt);
      } else {
        showErrorToast(
          err instanceof Error ? err.message : "記事の読み込みに失敗しました",
        );
      }
    } finally {
      loading = false;
      if (canEditDraft) {
        draftController.enable();
      }
    }
  };

  const applyBlog = (detail: Awaited<ReturnType<typeof fetchBlogDetail>>) => {
    articleId = String(detail.id);
    title = detail.title;
    category = detail.category;
    parentCategory = detail.parent_category ?? "";
    publishedAt = formatPublishedDate(detail.published_at);
    content = detail.content;
    status = detail.status;
    titleImageTemplate = detail.title_image_template || "diary";
  };

  const buildBlogPayload = (nextStatus: "public" | "private" = status) => ({
    title: mode === "about" ? "about" : title,
    content,
    category: mode === "about" ? "" : category,
    parent_category: mode === "about" ? "" : parentCategory,
    status: nextStatus,
    title_image_template:
      mode === "about" ? "diary" : titleImageTemplate || "diary",
    published_at: normalizePublishedDateForSave(publishedAt),
  });

  const reloadBlogImages = async (blogId: number) => {
    try {
      const images = await fetchBlogImages(blogId);
      blogImages = mapBlogImages(images.items);
    } catch {
      blogImages = [];
    }
  };

  const getMarkdownImageUploadPath = () =>
    resolvedBlogId === null ? "" : blogImageUploadPath(resolvedBlogId);

  const handleImageSelect = async (file: File) => {
    if (resolvedBlogId === null) {
      scrollToTop();
      showErrorToast("画像を保存するためには、一度記事を保存してください。");
      return;
    }

    saving = true;
    message = "";
    validationFields = {};

    try {
      await uploadBlogImage(resolvedBlogId, file);
      await reloadBlogImages(resolvedBlogId);
      toastTitle = "追加完了";
      toastMessage = "画像を追加しました。";
      toastTone = "success";
      toastOpen = true;
    } catch (err) {
      scrollToTop();
      showErrorToast(
        err instanceof Error ? err.message : "画像の追加に失敗しました",
      );
      validationFields = extractValidationFields(err) ?? {};
    } finally {
      saving = false;
    }
  };

  const deleteImage = async (imageId: number) => {
    if (resolvedBlogId === null) {
      scrollToTop();
      showErrorToast("画像を保存するためには、一度記事を保存してください。");
      return;
    }

    scrollToTop();
    message = "";
    validationFields = {};

    try {
      await deleteBlogImage(resolvedBlogId, imageId);
      await reloadBlogImages(resolvedBlogId);
      toastTitle = "削除完了";
      toastMessage = "画像を削除しました。";
      toastTone = "success";
      toastOpen = true;
    } catch (err) {
      scrollToTop();
      showErrorToast(
        err instanceof Error ? err.message : "画像の削除に失敗しました",
      );
    }
  };

  const handleImageDelete = async (item: BlogImageItem) => {
    if (resolvedBlogId === null) {
      scrollToTop();
      showErrorToast("画像を保存するためには、一度記事を保存してください。");
      return;
    }

    if (isMarkdownImageReferenced(content, resolvedBlogId, item.id)) {
      imageDeleteTarget = item;
      imageDeleteMessage =
        "本文で使用されている画像です。削除すると表示できなくなります。削除しますか？";
      imageDeleteOpen = true;
      return;
    }

    await deleteImage(item.id);
  };

  const copyTextToClipboard = async (text: string) => {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text);
      return;
    }

    const textarea = document.createElement("textarea");
    textarea.value = text;
    textarea.setAttribute("readonly", "true");
    textarea.style.position = "fixed";
    textarea.style.opacity = "0";
    document.body.appendChild(textarea);
    textarea.select();
    const copied = document.execCommand("copy");
    document.body.removeChild(textarea);
    if (!copied) {
      throw new Error("コピーできませんでした");
    }
  };

  const handleImageCopy = async (item: { imageUrl: string }) => {
    if (resolvedBlogId === null) {
      scrollToTop();
      showErrorToast("画像を保存するためには、一度記事を保存してください。");
      return;
    }

    try {
      const url = new URL(item.imageUrl, location.origin).toString();
      await copyTextToClipboard(url);
      toastTitle = "コピー完了";
      toastMessage = "URLをコピーしました。";
      toastTone = "success";
      toastOpen = true;
    } catch (err) {
      scrollToTop();
      showErrorToast(
        err instanceof Error ? err.message : "URLのコピーに失敗しました",
      );
    }
  };

  const handleImageInsert = (item: {
    id: number;
    imageUrl: string;
    altText?: string;
  }) => {
    if (resolvedBlogId === null) {
      return;
    }

    imageInsertRequest = {
      id: ++imageInsertRequestSeq,
      imageUrl: `${resolvedBlogId}/${item.id}.jpg`,
      altText: item.altText,
    };
  };

  const findMissingMarkdownImages = (markdown: string, blogId: number) => {
    const existingImageIds = new Set(blogImages.map((image) => image.id));
    const missing = new Set<string>();

    for (const ref of getMarkdownImageRefs(markdown)) {
      if (ref.blogId !== blogId) {
        continue;
      }

      if (!existingImageIds.has(ref.imageId)) {
        missing.add(ref.path);
      }
    }

    return [...missing];
  };

  const saveBlog = async () => {
    if (!navigator.onLine) {
      await draftController.save();
      toastTitle = "オフラインで保存済み";
      toastMessage =
        "サーバーには保存されていません。接続後に保存してください。";
      toastTone = "warning";
      toastOpen = true;
      return;
    }
    scrollToTop();
    saving = true;
    message = "";
    validationFields = {};

    try {
      const saved =
        mode === "new"
          ? await createBlog(buildBlogPayload())
          : await updateBlog(resolvedBlogId as number, buildBlogPayload());

      applyBlog(saved);

      if (mode === "new") {
        resolvedBlogId = saved.id;
        blogId = String(saved.id);
        location.hash = `#/blog-edit/${saved.id}`;
        void refreshBlogCount();
      }

      const missingImages = findMissingMarkdownImages(content, saved.id);
      if (missingImages.length > 0) {
        messageTone = "warning";
        message = `本文で参照している画像が見つかりません: ${missingImages.join(", ")}`;
      } else {
        message = "";
        messageTone = "success";
      }

      toastTitle = "保存完了";
      toastMessage =
        mode === "new" ? "記事を作成しました。" : "記事を保存しました。";
      toastTone = "success";
      toastOpen = true;
      await draftController.clear();
    } catch (err) {
      showErrorToast(
        err instanceof Error ? err.message : "記事の保存に失敗しました",
      );
      validationFields = extractValidationFields(err) ?? {};
    } finally {
      saving = false;
    }
  };

  const publishBlog = async () => {
    if (resolvedBlogId === null) {
      return;
    }

    publishing = true;
    validationFields = {};

    try {
      const saved = await updateBlog(
        resolvedBlogId,
        buildBlogPayload("public"),
      );
      applyBlog(saved);
      await publish("blog", resolvedBlogId);
      toastTitle = "公開開始";
      toastMessage =
        "記事を公開状態に更新し、公開用 HTML の再生成を開始しました。";
      toastTone = "success";
      toastOpen = true;
    } catch (err) {
      showErrorToast(
        err instanceof Error ? err.message : "公開処理に失敗しました",
      );
    } finally {
      publishing = false;
    }
  };

  const previewBlog = async () => {
    if (resolvedBlogId === null) {
      return;
    }

    previewing = true;
    validationFields = {};

    try {
      const preview = await createBlogPreview(
        mode === "about" ? "about" : (resolvedBlogId as number),
      );
      window.open(preview.displayUrl, "_blank", "noopener,noreferrer");
      toastTitle = "プレビュー生成";
      toastMessage = "プレビューを新しいタブで開きました。";
      toastTone = "success";
      toastOpen = true;
    } catch (err) {
      showErrorToast(
        err instanceof Error ? err.message : "プレビューの生成に失敗しました",
      );
    } finally {
      previewing = false;
    }
  };

  const confirmDelete = async () => {
    if (resolvedBlogId === null) {
      return;
    }

    scrollToTop();
    deleting = true;
    message = "";
    validationFields = {};

    try {
      await deleteBlog(resolvedBlogId);
      deleteOpen = false;
      toastTitle = "削除完了";
      toastMessage = "記事を削除しました。";
      toastTone = "success";
      toastOpen = true;
      void refreshBlogCount();
      location.hash = mode === "about" ? "#/dashboard" : "#/blogs";
    } catch (err) {
      showErrorToast(
        err instanceof Error ? err.message : "記事の削除に失敗しました",
      );
      deleteOpen = false;
    } finally {
      deleting = false;
    }
  };

  const confirmImageDelete = async () => {
    if (imageDeleteTarget === null) {
      imageDeleteOpen = false;
      return;
    }

    const target = imageDeleteTarget;
    imageDeleteOpen = false;
    imageDeleteTarget = null;
    imageDeleteMessage = "";
    await deleteImage(target.id);
  };

  const openDeleteDialog = () => {
    scrollToTop();
    deleteOpen = true;
  };

  const closeImageDeleteDialog = () => {
    imageDeleteOpen = false;
    imageDeleteTarget = null;
    imageDeleteMessage = "";
  };

  onMount(() => {
    scrollToTop();
    void loadTitleImageTemplates();
  });

  onDestroy(() => {
    void draftController.flush();
  });
</script>

<svelte:head>
  <title>{headerTitle} | micro-front</title>
</svelte:head>

<AdminHeader title={headerTitle}>
  <svelte:fragment slot="actions">
    <a class="admin-button" href={cancelHref}>
      {mode === "about" ? "ダッシュボードへ戻る" : "一覧に戻る"}
    </a>
  </svelte:fragment>
</AdminHeader>

{#if toastOpen}
  <Toast
    tone={toastTone}
    title={toastTitle}
    message={toastMessage}
    onClose={() => (toastOpen = false)}
  />
{/if}

{#if message}
  <FlashMessage
    tone={messageTone}
    title={messageTone === "success"
      ? "完了"
      : messageTone === "warning"
        ? "注意"
        : "エラー"}
    {message}
  />
{/if}

{#if draftStatus}
  <FlashMessage
    tone={draftStatus === "error" ? "warning" : "success"}
    title="ローカル下書き"
    message={draftStatus === "saving"
      ? "下書きを保存中です。"
      : draftStatus === "saved"
        ? "このブラウザに下書きを保存しました。"
        : "下書きを保存できませんでした。"}
  />
{/if}

{#if loading}
  <FlashMessage
    tone="success"
    title="読み込み中"
    message="管理API から記事情報を取得しています。"
  />
{/if}

<section class="admin-editor">
  <div class="admin-stack">
    <div class="admin-grid-2">
      <div class="admin-field">
        <span class="admin-label">ID</span>
        <div class="admin-static">{articleId || "..."}</div>
      </div>
      <div class="admin-field">
        <span class="admin-label">公開状態</span>
        <select
          class="admin-select"
          class:admin-select-error={Boolean(validationFields.status)}
          bind:value={status}
        >
          <option value="public">公開</option>
          <option value="private">非公開</option>
        </select>
        {#if validationFields.status}
          <p class="admin-error-message">{validationFields.status}</p>
        {/if}
      </div>
    </div>

    {#if mode !== "about"}
      <div class="admin-field">
        <label class="admin-label" for="blog-title">タイトル</label>
        <input
          id="blog-title"
          class="admin-input"
          class:admin-input-error={Boolean(validationFields.title)}
          type="text"
          bind:value={title}
          aria-describedby="blog-title-markup"
        />
        <p id="blog-title-markup" class="text-sm">
          <code>**太字**</code>、<code>*斜体*</code>、<code>[文字色]&#123;color=red&#125;</code>、
          <code>[ブランド色]&#123;color=brand&#125;</code>、
          <code>|</code>（画像のみ改行）、<code>&#92;|</code>（縦棒）
        </p>
        {#if validationFields.title}
          <p class="admin-error-message">{validationFields.title}</p>
        {/if}
      </div>

      <div class="admin-grid-2">
        <div class="admin-field">
          <label class="admin-label" for="category">カテゴリ</label>
          <select
            id="category"
            class="admin-select"
            class:admin-select-error={Boolean(
              validationFields.category || validationFields.parent_category,
            )}
            bind:value={selectedCategory}
            disabled={loading || saving || categoriesLoading}
            aria-invalid={Boolean(
              validationFields.category || validationFields.parent_category,
            )}
            aria-describedby={validationFields.category ||
            validationFields.parent_category
              ? "category-error"
              : undefined}
            on:change={(event) => selectCategory(event.currentTarget.value)}
          >
            <option value="">未分類</option>
            {#each categoryOptions as option (option.value)}
              <option value={option.value}>{option.label}</option>
            {/each}
            {#if currentCategoryMissing && category}
              <option value={selectedCategory}
                >{categoryOptionLabel(
                  parentCategory,
                  category,
                )}（現在の設定）</option
              >
            {:else if currentCategoryMissing}
              <option value={selectedCategory} disabled hidden>カテゴリを選択してください</option>
            {/if}
          </select>
          {#if categoriesLoading}
            <p class="admin-note" role="status">
              カテゴリ一覧を読み込んでいます。
            </p>
          {:else if categoriesError}
            <p class="admin-error-message" role="alert">{categoriesError}</p>
            <button class="admin-button" type="button" on:click={loadCategories}
              >カテゴリを再読み込み</button
            >
          {/if}
          {#if validationFields.category || validationFields.parent_category}
            <div id="category-error">
              {#if validationFields.category}
                <p class="admin-error-message">{validationFields.category}</p>
              {/if}
              {#if validationFields.parent_category}
                <p class="admin-error-message">
                  {validationFields.parent_category}
                </p>
              {/if}
            </div>
          {/if}
        </div>
        <div class="admin-field">
          <label class="admin-label" for="published-at">公開日</label>
          <input
            id="published-at"
            class="admin-input"
            class:admin-input-error={Boolean(validationFields.published_at)}
            type="text"
            placeholder="yyyy-mm-dd"
            bind:value={publishedAt}
          />
          {#if validationFields.published_at}
            <p class="admin-error-message">{validationFields.published_at}</p>
          {/if}
        </div>
      </div>

      <div class="admin-field">
        <span class="admin-label">タイトル画像テンプレート</span>
        <TitleImageTemplateSelector
          templates={titleImageTemplates}
          bind:value={titleImageTemplate}
          error={validationFields.title_image_template ?? ""}
        />
      </div>
    {/if}

    <div class="admin-field">
      <label class="admin-label" for="blog-content">本文</label>
      <MDInput
        id="blog-content"
        bind:value={content}
        error={validationFields.content ?? ""}
        {imageInsertRequest}
        imageUploadPath={getMarkdownImageUploadPath()}
        onImageUploaded={() => {
          if (resolvedBlogId !== null) {
            void reloadBlogImages(resolvedBlogId);
          }
        }}
      />
    </div>
  </div>

  <div class="blog-edit-images">
    <ImageUploader
      title="画像"
      note={imageNote}
      buttonLabel="画像を選択"
      items={blogImages}
      onCopyItem={(item) => handleImageCopy(item)}
      onInsertItem={(item) => handleImageInsert(item)}
      onSelectFile={handleImageSelect}
      onDeleteItem={(item) => handleImageDelete(item)}
    />
  </div>

  <FormActionButtons
    items={[
      { label: "キャンセル", href: cancelHref, variant: "ghost" },
      ...(resolvedBlogId !== null
        ? [
            {
              label: previewing ? "プレビュー生成中..." : "プレビューを表示",
              variant: "secondary" as const,
              onClick: previewBlog,
            },
          ]
        : []),
      {
        label: saving ? "保存中..." : mode === "new" ? "作成する" : "保存する",
        variant: "primary",
        onClick: saveBlog,
      },
      ...(showPublishButton
        ? [
            {
              label: publishing ? "再生成中..." : "記事を公開",
              variant: "secondary" as const,
              onClick: publishBlog,
            },
          ]
        : []),
      ...(showDeleteButton
        ? [
            {
              label: deleting ? "削除中..." : "削除",
              variant: "danger" as const,
              onClick: openDeleteDialog,
            },
          ]
        : []),
    ]}
  />
</section>

{#if showDeleteButton}
  <ConfirmDialog
    open={deleteOpen}
    title="削除確認"
    message={deleteMessage}
    onCancel={() => (deleteOpen = false)}
    onConfirm={confirmDelete}
  />
{/if}

<ConfirmDialog
  open={imageDeleteOpen}
  title="画像削除確認"
  message={imageDeleteMessage}
  confirmLabel="削除する"
  cancelLabel="キャンセル"
  onCancel={closeImageDeleteDialog}
  onConfirm={confirmImageDelete}
/>

<ConfirmDialog
  open={draftRestoreOpen}
  title="ローカル下書きを復元しますか？"
  message={draftRestoreMessage}
  confirmLabel="復元する"
  cancelLabel="下書きを破棄"
  confirmVariant="primary"
  onCancel={discardPendingDraft}
  onConfirm={restorePendingDraft}
/>

<style>
  .blog-edit-images {
    margin-top: 1.5rem;
  }
</style>

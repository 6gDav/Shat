<script lang="ts">
    import {
        messages,
        sendChatMessage,
    } from "../logic/manageWebSocketConn.svelte";
    import { user } from "../logic/userName.svelte";

    let { userName: selectedUserName, selectedIp } = $props<{
        userName: string;
        selectedIp: string;
    }>();

    let messageText = $state<string>("");
    let chatContainer = $state<HTMLDivElement>();
    let isGroupView = $derived(selectedUserName === "Group");

    let pastedFile = $state<File | null>(null);
    let pastedPreviewUrl = $state<string | null>(null);

    let currentChatMessages = $derived(
        messages.filter((msg) => {
            if (isGroupView) {
                return (
                    msg.type === "group" && selectedUserName.startsWith("Group")
                );
            }
            if (msg.type === "private") {
                const expectedRoomId = [user.initialIp, selectedIp]
                    .sort()
                    .join("_");
                return msg.roomId === expectedRoomId;
            }

            return false;
        }),
    );

    function processGivenFile(e: ClipboardEvent | DragEvent) {
        let items: DataTransferItemList | undefined;

        if (e instanceof ClipboardEvent) {
            items = e.clipboardData?.items;
        } else if (e instanceof DragEvent) {
            items = e.dataTransfer?.items;
        }

        if (!items) return;

        for (const item of items) {
            if (item.kind === "file") {
                const file: File | null = item.getAsFile();
                if (!file) continue;

                e.preventDefault();

                clearPastedFile();

                pastedFile = file;

                if (file.type.startsWith("image/")) {
                    pastedPreviewUrl = URL.createObjectURL(file);
                }

                break;
            }
        }
    }

    function handlePaste(e: ClipboardEvent) {
        processGivenFile(e);
    }

    function handleDragAndDrop(e: DragEvent) {
        processGivenFile(e);
    }

    function clearPastedFile() {
        if (pastedPreviewUrl) {
            URL.revokeObjectURL(pastedPreviewUrl);
        }
        pastedFile = null;
        pastedPreviewUrl = null;
    }

    function fileToBase64(file: File): Promise<string> {
        return new Promise((resolve, reject) => {
            const reader = new FileReader();
            reader.onload = () => resolve(reader.result as string);
            reader.onerror = (error) => reject(error);
            reader.readAsDataURL(file);
        });
    }

    async function sendMessageText() {
        if (!messageText?.trim() && !pastedFile) {
            alert(
                "Write something or paste a file if you want to send a message...",
            );
            return;
        }

        let fileData: string | undefined;
        if (pastedFile) {
            fileData = await fileToBase64(pastedFile);
            //console.log("Sendable file: ", pastedFile.name, pastedFile.type);
        }

        sendChatMessage(
            user.initialIp,
            selectedIp,
            messageText.trim(),
            selectedUserName === "Group" ? "group" : "private",
            user.userName,
            fileData,
        );

        messageText = "";
        clearPastedFile();
    }

    function handleKeyDown(e: KeyboardEvent) {
        if (e.key === "Enter") {
            sendMessageText();
        }
    }

    function isImage(base64Data: string): boolean {
        return base64Data.startsWith("data:image/");
    }

    $effect(() => {
        if (currentChatMessages.length && chatContainer) {
            chatContainer.scrollTop = chatContainer.scrollHeight;
        }
    });
</script>

<main class="chat-main">
    <div class="title-container">
        <h1 id="name-title">{selectedUserName}</h1>
        <h2 id="ip-title">{selectedIp}</h2>
    </div>

    <div class="messages-list" bind:this={chatContainer}>
        {#each currentChatMessages as msg}
            <div
                class="message-bubble"
                class:sent={msg.from === user.initialIp}
                class:received={msg.from !== user.initialIp}
            >
                <div class="message-text">
                    <strong class="sender-name">{msg.userName}:</strong>
                    {#if msg.text}
                        <span>{msg.text}</span>
                    {/if}
                </div>

                {#if msg.recivedFile}
                    <div class="message-attachment">
                        {#if isImage(msg.recivedFile)}
                            <img
                                src={msg.recivedFile}
                                alt="Sent attachment"
                                class="chat-image"
                            />
                        {:else}
                            <a
                                href={msg.recivedFile}
                                download="attachment-shat"
                                class="file-download-link"
                            >
                                📎 Download file
                            </a>
                        {/if}
                    </div>
                {/if}
            </div>
        {/each}
    </div>

    {#if pastedFile}
        <div class="preview-container">
            {#if pastedPreviewUrl}
                <img
                    src={pastedPreviewUrl}
                    alt="Pasted File"
                    class="preview-image"
                />
            {:else}
                <span class="preview-file-name">📎 {pastedFile.name}</span>
            {/if}
            <button
                type="button"
                class="remove-file-btn"
                onclick={clearPastedFile}
                title="Remove"
            >
                ✕
            </button>
        </div>
    {/if}

    <div class="input-container">
        <input
            type="text"
            placeholder="Write something or paste an image..."
            onpaste={handlePaste}
            ondragover={(e) => e.preventDefault()}
            ondrop={handleDragAndDrop}
            bind:value={messageText}
            onkeydown={handleKeyDown}
        />
        <button onclick={sendMessageText}>Send</button>
    </div>
</main>

<style>
    #name-title {
        font-size: 52px;
        margin: 0;
        color: #ffffff;
    }

    #ip-title {
        font-size: 25px;
        margin: 0;
        color: #ffffff;
        text-shadow: 4px 4px 6px rgba(0, 0, 0, 0.5);
        font-style: italic;
    }

    .chat-main {
        display: flex;
        flex-direction: column;
        height: 100vh;
        width: 100%;
        padding: 2rem;
        box-sizing: border-box;
        overflow: hidden;
    }

    .title-container {
        text-align: center;
        margin-bottom: 2rem;
        flex-shrink: 0;
    }

    .messages-list {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        flex: 1;
        overflow-y: auto;
        padding-right: 0.5rem;
    }

    .message-bubble {
        max-width: 60%;
        border-radius: 15px;
        padding: 0.75rem 1rem;
        word-break: break-word;
        color: white;
    }

    .sent {
        align-self: flex-end;
        background-color: #6366f1;
        border-bottom-right-radius: 2px;
    }

    .received {
        align-self: flex-start;
        background-color: #374151;
        border-bottom-left-radius: 2px;
    }

    .preview-container {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        padding: 0.5rem 0.75rem;
        margin-top: 0.5rem;
        background-color: rgba(255, 255, 255, 0.1);
        border-radius: 8px;
        width: fit-content;
        max-width: 100%;
    }

    .preview-image {
        max-height: 80px;
        border-radius: 6px;
        object-fit: cover;
    }

    .preview-file-name {
        color: #ffffff;
        font-size: 0.9rem;
    }

    .remove-file-btn {
        padding: 0.25rem 0.5rem;
        background-color: #ef4444;
        font-size: 0.8rem;
        border-radius: 50%;
    }

    .input-container {
        width: 100%;
        padding-top: 1rem;
        flex-shrink: 0;
        display: flex;
        gap: 0.75rem;
        align-items: center;
    }

    .sender-name {
        display: inline-block;
        font-size: 0.85rem;
        opacity: 0.8;
        margin-right: 0.25rem;
    }

    .message-attachment {
        margin-top: 0.5rem;
    }

    .chat-image {
        max-width: 100%;
        max-height: 250px;
        border-radius: 8px;
        display: block;
        object-fit: contain;
    }

    .file-download-link {
        display: inline-block;
        padding: 0.4rem 0.75rem;
        background-color: rgba(0, 0, 0, 0.25);
        color: #ffffff;
        text-decoration: none;
        border-radius: 6px;
        font-size: 0.9rem;
    }

    .file-download-link:hover {
        background-color: rgba(0, 0, 0, 0.4);
    }

    input {
        flex: 1;
        min-width: 0;
        padding: 0.75rem 1rem;
        border-radius: 8px;
        border: 1px solid rgba(255, 255, 255, 0.15);
        color: #000000;
        font-size: 16px;
        font-family: inherit;
        outline: none;
        transition: all 0.2s ease;
        box-sizing: border-box;
        -webkit-appearance: none;
        appearance: none;
    }

    button {
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 0.75rem;
        padding: 0.75rem 1.5rem;
        color: #ffffff;
        text-decoration: none;
        border-radius: 8px;
        font-size: 0.95rem;
        transition: all 0.2s ease;
        background-color: #002169;
        border: none;
        outline: none;
        font-family: inherit;
        cursor: pointer;
        white-space: nowrap;
    }

    button:hover {
        box-shadow: 0px 10px 25px rgba(0, 0, 0, 0.519);
    }

    button:active {
        transform: translateY(0);
    }

    @media (max-width: 765px) {
        input {
            width: 65%;
        }
    }
</style>

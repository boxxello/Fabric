<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import { Textarea } from "$lib/components/ui/textarea";
  import { messageStore } from '$lib/store/chat-store';
  import { systemPrompt, selectedPatternName } from '$lib/store/pattern-store';
  import { getToastStore } from '@skeletonlabs/skeleton';
  import { FileButton } from '@skeletonlabs/skeleton';
  import { Paperclip, Send } from 'lucide-svelte';
  import { get } from 'svelte/store';
  import { getTranscript } from '$lib/services/transcriptService';
  import { ChatService } from '$lib/services/ChatService';
  // import { obsidianSettings } from '$lib/store/obsidian-store';
  import { languageStore } from '$lib/store/language-store';
  import { obsidianSettings, updateObsidianSettings } from '$lib/store/obsidian-store';
  import { PdfConversionService } from '$lib/services/PdfConversionService';
  import { buildYouTubeAttachment, parseYouTubeVideoId, youtubeState } from '$lib/store/youtube-store';
  
  const pdfService = new PdfConversionService();
  



  const chatService = new ChatService();
  let userInput = "";
  let isYouTubeURL = false;
  const toastStore = getToastStore();
  let files: FileList | undefined = undefined;
  let uploadedFiles: string[] = [];
  let fileContents: string[] = [];
  let isProcessingFiles = false;
  let isSubmitting = false;
  let activeRunFiles: string[] = [];
  let activeRunYouTubeSummary = 'None';
  let fileButtonKey = false;

  function detectYouTubeURL(input: string): boolean {
    const youtubePattern = /(?:https?:\/\/)?(?:www\.)?(?:youtube\.com|youtu\.be)/i;
    return youtubePattern.test(input);
  }

  function handleInput(event: Event) {
    const target = event.target as HTMLTextAreaElement;
    userInput = target.value;
    
    const languageQualifiers = {
      '--en': 'en',
      '--fr': 'fr',
      '--es': 'es',
      '--de': 'de',
      '--zh': 'zh',
      '--ja': 'ja'
    };

    for (const [qualifier, lang] of Object.entries(languageQualifiers)) {
      if (userInput.includes(qualifier)) {
        languageStore.set(lang);
        userInput = userInput.replace(new RegExp(`${qualifier}\\s*`), '');
        break;
      }
    }

    isYouTubeURL = detectYouTubeURL(userInput);
  }

  async function handleFileUpload(e: Event) {
    if (!files || files.length === 0) return;

    const existingFiles = [...uploadedFiles];
    const existingContents = [...fileContents];
    const selectedFiles = Array.from(files);
    const remainingSlots = 5 - existingFiles.length;

    if (remainingSlots <= 0) {
      toastStore.trigger({
        message: 'Maximum 5 files allowed',
        background: 'variant-filled-error'
      });
      return;
    }

    const filesToProcess = selectedFiles.slice(0, remainingSlots);
    const skippedFiles = selectedFiles.length - filesToProcess.length;

    isProcessingFiles = true;
    try {
      // Add processing indicator to message store
      messageStore.update(messages => [...messages, {
        role: 'system',
        content: 'Processing files...',
        format: 'loading'
      }]);

      const nextFiles = [...existingFiles];
      const nextContents = [...existingContents];
      let attachedCount = 0;

      for (const file of filesToProcess) {
        const content = await readFileContent(file);
        nextFiles.push(file.name);
        nextContents.push(content);
        uploadedFiles = [...nextFiles];
        fileContents = [...nextContents];
        attachedCount++;

        // Update processing status per file
        messageStore.update(messages => {
          const newMessages = [...messages];
          const lastMessage = newMessages[newMessages.length - 1];
          if (lastMessage?.format === 'loading') {
            lastMessage.content = `Processing ${file.name} (${file.type})...`;
          }
          return newMessages;
        });
      }

      if (skippedFiles > 0) {
        const attachedLabel = `${attachedCount} file${attachedCount === 1 ? '' : 's'}`;
        toastStore.trigger({
          message: `Attached ${attachedLabel} and skipped ${skippedFiles} because of the 5-file limit.`,
          background: 'variant-filled-warning'
        });
      }

      // Remove processing message on completion
      messageStore.update(messages =>
        messages.filter(m => m.format !== 'loading')
      );

    } catch (error) {
      toastStore.trigger({
        message: 'Error processing files: ' + (error as Error).message,
        background: 'variant-filled-error'
      });

      // Clean up processing message on error
      messageStore.update(messages =>
        messages.filter(m => m.format !== 'loading')
      );
    } finally {
      isProcessingFiles = false;
    }
  }


  




  async function readFileContent(file: File): Promise<string> {
    // Handle PDF files
    if (file.type === 'application/pdf') {
      try {
        const markdown = await pdfService.convertToMarkdown(file);

        // Ensure we have valid content
        if (!markdown || markdown.trim().length === 0) {
          throw new Error('PDF conversion returned empty content');
        }

        return markdown;
      } catch (error) {
        console.error('PDF Conversion error:', {
          error,
          fileName: file.name,
          fileSize: file.size
        });

        const errorMessage = error instanceof Error
          ? error.message
          : 'Unknown error during PDF conversion';

        throw new Error(`Failed to convert PDF ${file.name}: ${errorMessage}`);
      }
    }

    // Handle text files
    return new Promise((resolve, reject) => {
      const reader = new FileReader();

      reader.onload = (e) => {
        const content = e.target?.result as string;
        resolve(content);
      };

      reader.onerror = () => {
        console.error('FileReader error:', {
          error: reader.error,
          fileName: file.name
        });
        reject(new Error(`Failed to read ${file.name}: ${reader.error?.message}`));
      };

      reader.readAsText(file);
    });
  }





  async function saveToObsidian(content: string) {
    if (!$obsidianSettings.saveToObsidian) {
      return;
    }
    
    if (!$obsidianSettings.noteName) {
      toastStore.trigger({
        message: 'Please enter a note name in Obsidian settings',
        background: 'variant-filled-error'
      });
      return;
    }

    if (!$selectedPatternName) {
      toastStore.trigger({
        message: 'No pattern selected',
        background: 'variant-filled-error'
      });
      return;
    }

    if (!content) {
      toastStore.trigger({
        message: 'No content to save',
        background: 'variant-filled-error'
      });
      return;
    }

    try {
      const response = await fetch('/obsidian', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          pattern: $selectedPatternName,
          noteName: $obsidianSettings.noteName,
          content
        })
      });

      const responseData = await response.json();
      
      if (!response.ok) {
        throw new Error(responseData.error || 'Failed to save to Obsidian');
      }
      // Add this after successful save
      updateObsidianSettings({ 
      saveToObsidian: false,  // Reset the save flag
      noteName: ''           // Clear the note name
      });
      toastStore.trigger({
        message: responseData.message || `Saved to Obsidian: ${responseData.fileName}`,
        background: 'variant-filled-success'
      });
    } catch (error) {
      console.error('Failed to save to Obsidian:', error);
      toastStore.trigger({
        message: error instanceof Error ? error.message : 'Failed to save to Obsidian',
        background: 'variant-filled-error'
      });
    }
  }

  // Centralized language instruction logic in ChatService.ts; YouTube flow now passes plain transcript and system prompt
  function extractYouTubeURLs(input: string): string[] {
      const youtubePattern = /(?:https?:\/\/)?(?:www\.)?(?:youtube\.com\/watch\?v=[\w-]+(?:&[^\s]*)?|youtu\.be\/[\w-]+(?:\?[^\s]*)?)/gi;
      return input.match(youtubePattern) || [];
  }

  async function replaceYouTubeURLsWithTranscripts(input: string): Promise<string> {
      const urls = extractYouTubeURLs(input);
      if (urls.length === 0) return input;

      let result = input;
      for (const url of urls) {
          const { transcript } = await getTranscript(url);
          result = result.replace(url, `[YouTube Transcript]:\n${transcript}`);
      }
      return result;
  }

  function getEffectiveYouTubeAttachmentLabel(
    input: string,
    state = get(youtubeState)
  ): string {
    const inlineVideoIds = new Set(
      extractYouTubeURLs(input)
        .map((url) => parseYouTubeVideoId(url))
        .filter((videoId): videoId is string => !!videoId)
    );
    return buildYouTubeAttachment(state, inlineVideoIds)?.label || 'None';
  }

  $: draftYouTubeSummary = getEffectiveYouTubeAttachmentLabel(userInput, $youtubeState);
  $: visibleYouTubeSummary = isSubmitting ? activeRunYouTubeSummary : draftYouTubeSummary;
  $: visibleFileSummary =
    isSubmitting
      ? (activeRunFiles.length > 0 ? `${activeRunFiles.length} attached` : 'None')
      : (uploadedFiles.length > 0 ? `${uploadedFiles.length} attached` : 'None');

  async function handleSubmit() {
    if (isSubmitting || isProcessingFiles || !userInput.trim()) return;

    try {
      isSubmitting = true;

      const inputText = userInput.trim();
      activeRunYouTubeSummary = getEffectiveYouTubeAttachmentLabel(inputText, get(youtubeState));

      messageStore.update(messages => [...messages, {
        role: 'user',
        content: inputText
      }]);

      messageStore.update(messages => [...messages, {
        role: 'system',
        content: isYouTubeURL ? 'Processing YouTube video...' : 'Processing...',
        format: 'loading'
      }]);

      userInput = "";
      const hadYouTubeURL = isYouTubeURL;
      isYouTubeURL = false;
      const filesForProcessing = [...uploadedFiles];
      const contentsForProcessing = [...fileContents];
      const currentYouTubeState = get(youtubeState);
      activeRunFiles = filesForProcessing;

      const processedText = hadYouTubeURL
        ? await replaceYouTubeURLsWithTranscripts(inputText)
        : inputText;

      const inlineVideoIds = new Set(
        extractYouTubeURLs(inputText)
          .map((url) => parseYouTubeVideoId(url))
          .filter((videoId): videoId is string => !!videoId)
      );
      const youtubeSourceAttachment = buildYouTubeAttachment(currentYouTubeState, inlineVideoIds);
      const contentWithYouTube = youtubeSourceAttachment
        ? `${processedText}\n\n${youtubeSourceAttachment.text}`
        : processedText;

      const contentWithFiles = contentsForProcessing.length > 0
        ? `${contentWithYouTube}\n\nFile Contents (${filesForProcessing.map(f => f.endsWith('.pdf') ? 'PDF' : 'Text').join(', ')}):\n${contentsForProcessing.join('\n\n---\n\n')}`
        : contentWithYouTube;

      const enhancedPrompt = contentsForProcessing.length > 0
        ? `${$systemPrompt}\nAnalyze and process the provided content according to these instructions.`
        : $systemPrompt;

      try {
        const stream = await chatService.streamChat(contentWithFiles, enhancedPrompt);
        let streamFailed = false;

        await chatService.processStream(
          stream,
          (content, response) => {
            messageStore.update(messages => {
              const newMessages = [...messages];
              const loadingIndex = newMessages.findIndex(m => m.format === 'loading');
              if (loadingIndex !== -1) {
                newMessages.splice(loadingIndex, 1);
              }

              const lastMessage = newMessages[newMessages.length - 1];
              if (lastMessage?.role === 'assistant') {
                lastMessage.content += content;
                lastMessage.format = response?.format;
              } else {
                newMessages.push({
                  role: 'assistant',
                  content,
                  format: response?.format
                });
              }
              return newMessages;
            });
          },
          (error) => {
            streamFailed = true;
            messageStore.update(messages =>
              messages.filter(m => m.format !== 'loading')
            );
            console.error('Stream processing error:', error);

            messageStore.update(messages => [...messages, {
              role: 'system',
              content: `Error: ${error instanceof Error ? error.message : String(error)}`,
              format: 'plain'
            }]);
          }
        );

        if (!streamFailed) {
          uploadedFiles = [];
          fileContents = [];
          fileButtonKey = !fileButtonKey;
        }
      } catch (error) {
        messageStore.update(messages =>
          messages.filter(m => m.format !== 'loading')
        );
        throw error;
      }
    } catch (error) {
      console.error('Chat submission error:', error);

      messageStore.update(messages =>
        messages.filter(m => m.format !== 'loading')
      );

      messageStore.update(messages => [...messages, {
        role: 'system',
        content: `Error: ${error instanceof Error ? error.message : String(error)}`,
        format: 'plain'
      }]);
    } finally {
      messageStore.update(messages =>
        messages.filter(m => m.format !== 'loading')
      );
      isSubmitting = false;
      activeRunFiles = [];
      activeRunYouTubeSummary = 'None';
    }
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      handleSubmit();
    }
  }
</script>

<div class="flex h-full flex-col p-2">
  <div class="flex min-h-0 flex-1 flex-col rounded-lg bg-primary-800/30">
    <div class="flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-white/5 px-3 py-2 text-[11px] text-white/65">
      <span class="min-w-0 truncate">
        Pattern: {$selectedPatternName || 'None'}
      </span>
      <span class="min-w-0 truncate">
        YouTube: {visibleYouTubeSummary}
      </span>
      <span class="min-w-0 truncate">
        Files: {visibleFileSummary}
      </span>
    </div>
    <Textarea
      bind:value={userInput}
      on:input={handleInput}
      on:keydown={handleKeydown}
      placeholder="Enter your message (YouTube URLs will be automatically processed)..."
      class="min-h-0 w-full flex-1 resize-none border-none bg-transparent p-3 text-sm transition-colors focus:ring-0"
    />
    <div class="flex items-center justify-between gap-3 border-t border-white/5 px-3 py-2">
      <div class="min-w-0 text-xs text-white/40">
        <span>Shift+Enter for newline</span>
      </div>
      <div class="flex shrink-0 items-center gap-2">
      {#key fileButtonKey}
        <FileButton
          name="file-upload"
          button="btn-icon variant-ghost"
          bind:files
          on:change={handleFileUpload}
          disabled={isSubmitting || isProcessingFiles || uploadedFiles.length >= 5}
          class="h-9 w-9 rounded-full bg-primary-800/30 transition-colors hover:bg-primary-800/50"
        >
        <Paperclip class="w-5 h-5" /> 
       
        </FileButton>
      {/key}
        <Button
          type="button"
          variant="ghost"
          size="icon"
          name="send"
          on:click={handleSubmit}
          disabled={isSubmitting || isProcessingFiles || !userInput.trim()}
          class="h-9 w-9 rounded-full bg-primary-800/30 transition-colors hover:bg-primary-800/50 disabled:opacity-30"
        >
          <Send class="w-5 h-5" />
        </Button>
      </div>
    </div>
  </div>
</div>

<style>
  :global(textarea) {
    scrollbar-width: thin;
    scrollbar-color: rgba(255, 255, 255, 0.2) transparent;
  }

  :global(textarea::-webkit-scrollbar) {
    width: 6px;
  }

  :global(textarea::-webkit-scrollbar-track) {
    background: transparent;
  }

  :global(textarea::-webkit-scrollbar-thumb) {
    background-color: rgba(255, 255, 255, 0.2);
    border-radius: 3px;
  }

  :global(textarea::-webkit-scrollbar-thumb:hover) {
    background-color: rgba(255, 255, 255, 0.3);
  }

  :global(textarea::selection) {
    background-color: rgba(255, 255, 255, 0.1);
  }
</style>

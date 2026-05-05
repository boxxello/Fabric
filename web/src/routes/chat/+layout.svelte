<div class="chat-route">
  <slot />
</div>

<style>
  .chat-route {
    display: flex;
    flex: 1 1 auto;
    height: calc(100vh - 8rem);
    height: calc(100dvh - 8rem);
    min-height: calc(100vh - 8rem);
    width: 100%;
  }

  .chat-route :global(.chat-container) {
    flex: 1 1 auto;
    min-height: 0;
  }
</style>

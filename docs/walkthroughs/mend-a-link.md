# Mend how a link looks

Send someone a link to the kite shop, and all they see is its name. You'll give it more to say.

1. Open the [practice site](README.md) and press **Share** in the rail. Under the title and the description is the link as eight places would show it. They're all nearly empty.

![Share, with the title, an empty description, and previews of the link in eight places](../img/share-light.webp#gh-light-mode-only)
![Share, with the title, an empty description, and previews of the link in eight places](../img/share-dark.webp#gh-dark-mode-only)

2. Look at the list of tags, below the previews. **description** is **Not there**, and neither is **og:image**.
3. Type a description, such as *Four kites, sewn by hand. Tell us your wind and we'll say which one flies.* The previews change as you type, and the count says how much room is left.
4. Press **Copy the tags to add**, and paste them into the `<head>` of `index.html`. Save it, and the page loads again with them in place.
5. For the picture, add this too:

   ```html
   <meta property="og:image" content="https://your-site.example/card.png">
   ```

   It has to be a whole address, starting with `https://`, because the place that shows the link fetches it from elsewhere. Make it at least 600 × 315. An SVG isn't shown. This address is made up, so Share says that it can't be reached. With one of your own, the picture shows.

Each place decides for itself how a link looks, and some change it without saying. The previews are close, not exact.

# Test a form

The kite shop's order form has nine fields, one of which wants a picture. You'll fill it in at every width without typing any of it.

1. Open the [practice site](README.md) and press **Order** in any pane. They all go there.
2. Press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>P</kbd>, type `fill`, and choose **Fill the form in with test data**. Eight fields are filled in, in every pane. The strip along the bottom says to press the ninth, which wants a file.
3. Do the same again and choose **with long and awkward text**. Names get accents, and the note gets long. Look for anything that's cut off or pushed out of place.
4. Then choose **with mistakes**. What's required is left empty, the email address isn't one, and five kites are ordered where four is the most.

![The order form filled in with mistakes, in three panes at once](../img/form-light.webp#gh-light-mode-only)
![The order form filled in with mistakes, in three panes at once](../img/form-dark.webp#gh-dark-mode-only)

5. Press **Send the order**. The browser stops at the first field that's wrong, as it would for a visitor. The app never presses it for you.
6. Press the file field. You're offered samples that the app makes, and never a file of yours.

![The choice of sample files: one that is fine, one of the wrong type, an empty one, a large one and one with an awkward name](../img/sample-light.webp#gh-light-mode-only)
![The choice of sample files: one that is fine, one of the wrong type, an empty one, a large one and one with an awkward name](../img/sample-dark.webp#gh-dark-mode-only)

7. Choose **One of a type it doesn't take**, press **Give it**, and see whether the form notices. This one doesn't, because `accept` is only a hint to the browser. That's a fault to mend in your own code, and an easy one to miss.

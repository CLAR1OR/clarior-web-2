// On touch devices there is no hover, so tapping the name toggles clarior<->ruben.
(function () {
  var n = document.getElementById("name");
  if (!n) return;
  n.addEventListener("click", function () {
    n.classList.toggle("swapped");
  });
  n.addEventListener("keydown", function (e) {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      n.classList.toggle("swapped");
    }
  });
})();

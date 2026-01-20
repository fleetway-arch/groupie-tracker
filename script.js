function makeVisible(divId) {
    document.getElementById(divId).style.display = "flex";
}

// Script runs after the DOM is fully loaded
document.addEventListener("DOMContentLoaded", function() {
    document.getElementById("showLocationsButton").addEventListener("click", function() {
        makeVisible("locationsDiv");
    });
    document.getElementById("showDatesButton").addEventListener("click", function() {
        makeVisible("datesDiv");
    });
});

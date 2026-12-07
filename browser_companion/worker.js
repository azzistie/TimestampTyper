chrome.action.onClicked.addListener(async tab => {
  if (!tab.id) return;
  try {
    await chrome.scripting.executeScript({target:{tabId:tab.id,allFrames:true},files:['bridge.js']});
  } catch (_) {
    try {await chrome.scripting.executeScript({target:{tabId:tab.id},files:['bridge.js']});}
    catch (_) {await chrome.action.setBadgeText({tabId:tab.id,text:'ERR'});return;}
  }
  await chrome.action.setBadgeText({tabId:tab.id,text:'ON'});
});

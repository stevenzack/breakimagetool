import {HandleFiles,DoOpenFiles,DoOpenDir} from '../wailsjs/go/main/App'


document.getElementById('openFiles').addEventListener('click',function(){
    DoOpenFiles();
})
document.getElementById('openDir').addEventListener('click',DoOpenDir)

